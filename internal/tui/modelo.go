// Paquete tui es la aplicación Bubble Tea que se sirve en cada sesión SSH.
package tui

import (
	"fmt"
	"math"
	"math/rand"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/harmonica"
	"github.com/charmbracelet/lipgloss"

	"github.com/alfonsoadiego/alfonsoadiego-ssh/internal/cv"
)

const (
	fpsAnim   = 30
	fpsReposo = 8
	desplaz   = 5.0 // columnas que se desliza el contenido al cambiar de sección
)

// Estado lo comparte el modelo con el servidor para saber cómo acabó la sesión.
type Estado struct {
	PorTiempo bool
	// R es el renderer de la sesión, para reutilizarlo al despedirse sin
	// volver a consultar al terminal.
	R *lipgloss.Renderer
}

type tickMsg time.Time

func tick(fps int) tea.Cmd {
	return tea.Tick(time.Second/time.Duration(fps), func(t time.Time) tea.Msg { return tickMsg(t) })
}

type estrella struct {
	x, y       int
	fase, velo float64
}

type Modelo struct {
	cv  *cv.CV
	e   estilos
	est *Estado

	ancho, alto int
	enIntro     bool
	introProg   float64
	introVel    float64
	introPausa  time.Duration
	estrellas   []estrella

	sec              int
	tabX, tabXV      float64
	tabW, tabWV      float64
	desliz, deslizV  float64
	resorte, muelleT harmonica.Spring

	fase      float64
	t         float64
	vp        viewport.Model
	contenido []string // por sección, ya ajustado al ancho
	anchoCont int
	margen    int // margen izquierdo del contenido
	altCab    int

	fin         time.Time
	ultimaTecla time.Time
	inactividad time.Duration
	ultimoTick  time.Time
}

func Nuevo(c *cv.CV, r *lipgloss.Renderer, ancho, alto int, duracion, inactividad time.Duration, est *Estado) Modelo {
	m := Modelo{
		cv:          c,
		e:           nuevosEstilos(r),
		est:         est,
		enIntro:     true,
		resorte:     harmonica.NewSpring(harmonica.FPS(fpsAnim), 7.0, 0.75),
		muelleT:     harmonica.NewSpring(harmonica.FPS(fpsAnim), 1.6, 1.0),
		fin:         time.Now().Add(duracion),
		ultimaTecla: time.Now(),
		inactividad: inactividad,
		ultimoTick:  time.Now(),
		vp:          viewport.New(0, 0),
	}
	m.redimensionar(ancho, alto)
	return m
}

func (m Modelo) Init() tea.Cmd { return tick(fpsAnim) }

// ---------- disposición ----------

func (m *Modelo) usaRotulo() bool {
	r := rotulo(m.cv.Nombre)
	return r != nil && m.ancho >= len([]rune(r[0]))+6 && m.alto >= 24
}

func (m *Modelo) redimensionar(ancho, alto int) {
	m.ancho, m.alto = max(ancho, 20), max(alto, 8)
	m.anchoCont = min(m.ancho-4, 92)
	m.margen = (m.ancho - m.anchoCont) / 2
	if m.usaRotulo() {
		m.altCab = 9
	} else {
		m.altCab = 6
	}
	m.vp.Width = m.ancho
	m.vp.Height = max(m.alto-m.altCab-2, 3)
	interior := m.anchoCont
	if interior >= 60 {
		interior -= int(2 * desplaz)
	}
	m.contenido = make([]string, len(nombresSecciones))
	for i := range nombresSecciones {
		m.contenido[i] = renderSeccion(i, m.cv, m.e, interior)
	}
	m.sembrarEstrellas()
	x, w := m.posTab(m.sec)
	m.tabX, m.tabW = x, w
	m.volcarContenido()
}

func (m *Modelo) sembrarEstrellas() {
	rng := rand.New(rand.NewSource(42))
	n := m.ancho * m.alto / 28
	m.estrellas = make([]estrella, n)
	for i := range m.estrellas {
		m.estrellas[i] = estrella{rng.Intn(m.ancho), rng.Intn(m.alto), rng.Float64() * 6.28, 0.6 + rng.Float64()*2}
	}
}

// etiquetas de pestaña según el ancho disponible.
func (m *Modelo) etiquetas() []string {
	nombres := nombresSecciones
	if m.ancho < 60 {
		nombres = nombresCortos
	}
	out := make([]string, len(nombres))
	for i, n := range nombres {
		out[i] = fmt.Sprintf("%d %s", i+1, n)
	}
	return out
}

const sepTabs = "   "

func (m *Modelo) anchoTabs() int {
	w := 0
	for i, t := range m.etiquetas() {
		if i > 0 {
			w += len(sepTabs)
		}
		w += lipgloss.Width(t)
	}
	return w
}

// posTab devuelve la x (relativa al inicio de las pestañas) y ancho de la pestaña i.
func (m *Modelo) posTab(i int) (float64, float64) {
	x := 0
	for j, t := range m.etiquetas() {
		w := lipgloss.Width(t)
		if j == i {
			return float64(x), float64(w)
		}
		x += w + len(sepTabs)
	}
	return 0, 0
}

// ---------- actualización ----------

func (m *Modelo) irA(i int) {
	if i < 0 || i >= len(nombresSecciones) || i == m.sec {
		return
	}
	if m.anchoCont >= 60 {
		if i > m.sec {
			m.desliz = desplaz
		} else {
			m.desliz = -desplaz
		}
	} else {
		m.desliz = 0.01
	}
	m.sec = i
	m.vp.GotoTop()
}

func (m *Modelo) animando() bool {
	if m.enIntro {
		return true
	}
	x, w := m.posTab(m.sec)
	return math.Abs(m.tabX-x) > 0.05 || math.Abs(m.tabW-w) > 0.05 ||
		math.Abs(m.tabXV) > 0.05 || math.Abs(m.desliz) > 0.02 || math.Abs(m.deslizV) > 0.05
}

// progreso de la transición de contenido (0 recién cambiado, 1 asentado).
func (m *Modelo) progreso() float64 {
	if m.anchoCont < 60 {
		return 1
	}
	return 1 - math.Min(math.Abs(m.desliz)/desplaz, 1)
}

func (m *Modelo) volcarContenido() {
	off := 0
	interior := m.anchoCont
	extra := 0
	if interior >= 60 {
		extra = int(desplaz)
		off = int(math.Round(m.desliz))
	}
	pre := strings.Repeat(" ", max(m.margen+extra+off, 0))
	lineas := strings.Split(m.contenido[m.sec], "\n")
	p := m.progreso()
	visibles := len(lineas)
	if p < 1 {
		visibles = int(math.Ceil(p*float64(m.vp.Height+4))) + 1
	}
	for i := range lineas {
		if i >= visibles {
			lineas[i] = ""
			continue
		}
		lineas[i] = pre + lineas[i]
	}
	y := m.vp.YOffset
	m.vp.SetContent(strings.Join(lineas, "\n"))
	m.vp.SetYOffset(y)
}

func (m Modelo) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.redimensionar(msg.Width, msg.Height)
		return m, nil

	case tickMsg:
		ahora := time.Time(msg)
		dt := ahora.Sub(m.ultimoTick)
		m.ultimoTick = ahora
		m.t += dt.Seconds()
		m.fase += dt.Seconds() * 0.035
		if ahora.After(m.fin) || ahora.Sub(m.ultimaTecla) > m.inactividad {
			m.est.PorTiempo = true
			return m, tea.Quit
		}
		if m.enIntro {
			m.introProg, m.introVel = m.muelleT.Update(m.introProg, m.introVel, 1)
			if m.introProg > 0.995 {
				m.introPausa += dt
				if m.introPausa > 1200*time.Millisecond {
					m.salirIntro()
				}
			}
			return m, tick(fpsAnim)
		}
		if m.animando() {
			x, w := m.posTab(m.sec)
			m.tabX, m.tabXV = m.resorte.Update(m.tabX, m.tabXV, x)
			m.tabW, m.tabWV = m.resorte.Update(m.tabW, m.tabWV, w)
			m.desliz, m.deslizV = m.resorte.Update(m.desliz, m.deslizV, 0)
			m.volcarContenido()
			return m, tick(fpsAnim)
		}
		return m, tick(fpsReposo)

	case tea.KeyMsg:
		m.ultimaTecla = time.Now()
		k := msg.String()
		if k == "ctrl+c" || k == "q" || k == "esc" {
			return m, tea.Quit
		}
		if m.enIntro {
			m.salirIntro()
			return m, nil
		}
		switch k {
		case "right", "l", "tab":
			m.irA((m.sec + 1) % len(nombresSecciones))
		case "left", "h", "shift+tab":
			m.irA((m.sec + len(nombresSecciones) - 1) % len(nombresSecciones))
		case "1", "2", "3", "4":
			m.irA(int(k[0] - '1'))
		case "home", "g":
			m.vp.GotoTop()
		case "end", "G":
			m.vp.GotoBottom()
		default:
			var cmd tea.Cmd
			m.vp, cmd = m.vp.Update(msg)
			return m, cmd
		}
		m.volcarContenido()
		return m, nil
	}
	return m, nil
}

func (m *Modelo) salirIntro() {
	m.enIntro = false
	m.introProg = 1
	m.tabX, m.tabW = 0, 0 // la barra crece desde la izquierda
	m.desliz = desplaz
	m.volcarContenido()
}

// ---------- vista ----------

func (m Modelo) View() string {
	if m.enIntro {
		return m.vistaIntro()
	}
	return m.vistaPrincipal()
}

func (m Modelo) filaEstrellas(y int) string {
	fila := []rune(strings.Repeat(" ", m.ancho))
	brillo := make([]float64, m.ancho)
	for _, s := range m.estrellas {
		if s.y == y && s.x < m.ancho {
			fila[s.x] = '·'
			brillo[s.x] = (math.Sin(m.t*s.velo+s.fase) + 1) / 2
		}
	}
	var b strings.Builder
	for x, ch := range fila {
		if ch == ' ' {
			b.WriteRune(' ')
			continue
		}
		v := brillo[x]
		simbolo := "·"
		switch {
		case v > 0.92:
			simbolo = "✦"
		case v > 0.7:
			simbolo = "∙"
		case v < 0.15:
			simbolo = " "
		}
		gris := int(60 + v*170)
		col := fmt.Sprintf("#%02x%02x%02x", gris, gris, min(gris+30, 255))
		b.WriteString(m.e.r.NewStyle().Foreground(lipgloss.Color(col)).Render(simbolo))
	}
	return b.String()
}

func (m Modelo) vistaIntro() string {
	var bloque []string
	if m.usaRotulo() {
		bloque = strings.Split(m.e.pintarRotulo(rotulo(m.cv.Nombre), m.fase, m.introProg), "\n")
	} else {
		n := int(math.Round(m.introProg * float64(len([]rune(m.cv.Nombre)))))
		bloque = []string{m.e.grad(string([]rune(m.cv.Nombre)[:n]), m.fase, 0.04, true)}
	}
	tit := []rune(m.cv.Titular)
	n := int(math.Round(math.Max(0, (m.introProg-0.3)/0.7) * float64(len(tit))))
	cursor := ""
	if n < len(tit) || int(m.t*2)%2 == 0 {
		cursor = m.e.rosa.Render("▌")
	}
	bloque = append(bloque, "", m.e.texto.Render(string(tit[:n]))+cursor, "", "")
	if m.introProg > 0.9 {
		bloque = append(bloque, m.e.tenue.Render("pulsa cualquier tecla"))
	} else {
		bloque = append(bloque, "")
	}

	arriba := max((m.alto-len(bloque))/2, 0)
	lineas := make([]string, 0, m.alto)
	for y := 0; y < m.alto; y++ {
		i := y - arriba
		if i >= 0 && i < len(bloque) {
			lineas = append(lineas, lipgloss.PlaceHorizontal(m.ancho, lipgloss.Center, bloque[i]))
		} else {
			lineas = append(lineas, m.filaEstrellas(y))
		}
	}
	return strings.Join(lineas, "\n")
}

func (m Modelo) cabecera() string {
	centro := func(s string) string { return lipgloss.PlaceHorizontal(m.ancho, lipgloss.Center, s) }
	var ls []string
	ls = append(ls, "")
	if m.usaRotulo() {
		for _, l := range strings.Split(m.e.pintarRotulo(rotulo(m.cv.Nombre), m.fase, 1), "\n") {
			ls = append(ls, centro(l))
		}
		ls = append(ls, centro(m.e.tenue.Render(m.cv.Titular)), "")
	} else {
		ls = append(ls, centro(m.e.grad(m.cv.Nombre, m.fase, 0.04, true)))
		ls = append(ls, centro(m.e.tenue.Render(m.cv.Titular)))
	}

	// pestañas
	ets := m.etiquetas()
	var tabs []string
	for i, t := range ets {
		if i == m.sec {
			tabs = append(tabs, m.e.negrita.Render(t))
		} else {
			tabs = append(tabs, m.e.tenue.Render(t))
		}
	}
	linTabs := strings.Join(tabs, sepTabs)
	inicio := (m.ancho - m.anchoTabs()) / 2
	ls = append(ls, strings.Repeat(" ", max(inicio, 0))+linTabs)

	// subrayado animado
	total := m.anchoTabs()
	x := int(math.Round(m.tabX))
	w := int(math.Round(m.tabW))
	x = min(max(x, 0), total)
	w = min(max(w, 0), total-x)
	var b strings.Builder
	b.WriteString(strings.Repeat(" ", max(inicio, 0)))
	b.WriteString(m.e.tenue.Render(strings.Repeat("─", x)))
	b.WriteString(m.e.grad(strings.Repeat("━", w), m.fase*3, 0.06, true))
	b.WriteString(m.e.tenue.Render(strings.Repeat("─", total-x-w)))
	ls = append(ls, b.String(), "")
	return strings.Join(ls, "\n")
}

func (m Modelo) pie() string {
	k, d := m.e.tecla.Render, m.e.tenue.Render
	ayuda := k("←→") + d(" sección  ") + k("↑↓") + d(" desplazar  ") + k("1-4") + d(" ir  ") + k("q") + d(" salir")
	if m.anchoCont < 56 {
		ayuda = k("←→") + d(" ") + k("↑↓") + d(" ") + k("q") + d(" salir")
	}
	queda := time.Until(m.fin).Round(time.Second)
	if queda < 0 {
		queda = 0
	}
	der := d(fmt.Sprintf("⏱ %d:%02d", int(queda.Minutes()), int(queda.Seconds())%60))
	if m.vp.TotalLineCount() > m.vp.Height {
		der = m.e.cian.Render(fmt.Sprintf("%3.0f%%", m.vp.ScrollPercent()*100)) + d("  ") + der
	}
	hueco := m.anchoCont - lipgloss.Width(ayuda) - lipgloss.Width(der)
	if hueco < 1 {
		der, hueco = "", m.anchoCont-lipgloss.Width(ayuda)
	}
	return "\n" + strings.Repeat(" ", m.margen) + ayuda + strings.Repeat(" ", max(hueco, 1)) + der
}

func (m Modelo) vistaPrincipal() string {
	return m.cabecera() + "\n" + m.vp.View() + m.pie()
}
