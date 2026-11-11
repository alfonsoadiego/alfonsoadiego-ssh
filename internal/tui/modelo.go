// Paquete tui es la aplicación Bubble Tea que se sirve en cada sesión SSH
// (o en la terminal propia con -local).
//
// Bubble Tea sigue el patrón Elm: un Modelo con el estado, Update que lo
// cambia en respuesta a mensajes (teclas, fotogramas, cambios de tamaño) y
// View que lo pinta. Está repartido así:
//
//	modelo.go       estado, Update y animaciones
//	disposicion.go  medidas y posiciones según el tamaño de la terminal
//	vista.go        pintado de la intro, cabecera, contenido y pie
//	secciones.go    contenido de cada sección a partir del CV
//	estilos.go      colores, degradados y etiquetas
//	banner.go       la fuente de bloques del rótulo grande
package tui

import (
	"math"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/harmonica"
	"github.com/charmbracelet/lipgloss"

	"github.com/alfonsoadiego/alfonsoadiego-ssh/internal/cv"
)

const (
	fpsAnim   = 30  // fotogramas por segundo mientras algo se mueve
	fpsReposo = 8   // en reposo solo cambian el degradado y el reloj
	desplaz   = 5.0 // columnas que se desliza el contenido al cambiar de sección

	pausaIntro = 1200 * time.Millisecond // tiempo con el rótulo completo antes de entrar
)

// Estado lo comparte el modelo con el servidor para saber cómo acabó la sesión.
type Estado struct {
	PorTiempo bool // la sesión terminó por duración máxima o inactividad
	Tema      Tema // tema activo al salir, para despedirse con sus colores
	// R es el renderer de la sesión, para reutilizarlo al despedirse sin
	// volver a consultar a la terminal.
	R *lipgloss.Renderer
}

// tickMsg es un fotograma. Hay una sola cadena de ticks: cada tick programa
// el siguiente, más rápido si hay animación en curso.
type tickMsg time.Time

func tick(fps int) tea.Cmd {
	return tea.Tick(time.Second/time.Duration(fps), func(t time.Time) tea.Msg { return tickMsg(t) })
}

// estrella del cielo de la intro; brilla según sin(t·velo + fase).
type estrella struct {
	x, y       int
	fase, velo float64
}

// Modelo es el estado completo de una sesión.
type Modelo struct {
	cv  *cv.CV
	e   estilos // colores del tema activo
	est *Estado

	// Tema activo (índice en Temas) y aviso temporal al cambiarlo.
	tema       int
	aviso      string
	avisoHasta time.Time

	// Terminal y disposición (ver disposicion.go).
	ancho, alto   int
	anchoCont     int      // ancho de la columna de contenido
	anchoInterior int      // ancho real del texto (sin el margen del deslizado)
	margen        int      // margen izquierdo de esa columna
	altCab        int      // líneas que ocupa la cabecera
	contenido     []string // cada sección ya pintada y ajustada al ancho
	vp            viewport.Model

	// Intro: el rótulo se revela mientras introProg va de 0 a 1.
	enIntro    bool
	introProg  float64
	introVel   float64
	introPausa time.Duration
	estrellas  []estrella

	// Sección activa y animaciones con muelle (Harmonica). Cada valor
	// animado lleva su velocidad al lado (…V) porque el muelle la necesita.
	sec             int
	tabX, tabXV     float64          // posición del subrayado de la pestaña
	tabW, tabWV     float64          // ancho del subrayado
	desliz, deslizV float64          // desplazamiento del contenido al entrar
	resorte         harmonica.Spring // rápido y con algo de rebote
	muelleIntro     harmonica.Spring // lento y sin rebote

	// Tiempo.
	t           float64 // segundos desde el inicio (parpadeo de estrellas)
	fase        float64 // avance del degradado del nombre
	ultimoTick  time.Time
	fin         time.Time // fin de la sesión por duración máxima
	ultimaTecla time.Time
	inactividad time.Duration
}

// Nuevo crea el modelo para una terminal de ancho×alto.
func Nuevo(c *cv.CV, r *lipgloss.Renderer, ancho, alto int, duracion, inactividad time.Duration, est *Estado) Modelo {
	ahora := time.Now()
	m := Modelo{
		cv:          c,
		e:           nuevosEstilos(r, Temas[0]),
		est:         est,
		enIntro:     true,
		resorte:     harmonica.NewSpring(harmonica.FPS(fpsAnim), 7.0, 0.75),
		muelleIntro: harmonica.NewSpring(harmonica.FPS(fpsAnim), 1.6, 1.0),
		fin:         ahora.Add(duracion),
		ultimaTecla: ahora,
		inactividad: inactividad,
		ultimoTick:  ahora,
		vp:          viewport.New(0, 0),
	}
	m.est.Tema = Temas[0]
	m.redimensionar(ancho, alto)
	return m
}

func (m Modelo) Init() tea.Cmd { return tick(fpsAnim) }

// rotarTema pasa al siguiente tema y vuelve a pintar el contenido con él.
func (m *Modelo) rotarTema() {
	m.tema = (m.tema + 1) % len(Temas)
	t := Temas[m.tema]
	m.e = nuevosEstilos(m.e.r, t)
	m.est.Tema = t
	m.aviso = "tema " + t.Nombre
	m.avisoHasta = time.Now().Add(2500 * time.Millisecond)
	y := m.vp.YOffset
	m.redimensionar(m.ancho, m.alto)
	m.vp.SetYOffset(y)
}

// Tema devuelve el tema activo.
func (m Modelo) Tema() Tema { return Temas[m.tema] }

// Seccion devuelve el índice de la sección activa.
func (m Modelo) Seccion() int { return m.sec }

// EnIntro dice si aún se está mostrando la intro.
func (m Modelo) EnIntro() bool { return m.enIntro }

// irA cambia a la sección i y arranca la transición: el contenido parte
// desplazado (a la derecha si avanzas, a la izquierda si retrocedes) y el
// muelle lo devuelve a 0.
func (m *Modelo) irA(i int) {
	if i < 0 || i >= len(nombresSecciones) || i == m.sec {
		return
	}
	if m.anchoCont >= anchoMinDesliz {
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
	if m.anchoCont < anchoMinDesliz {
		return 1
	}
	return 1 - math.Min(math.Abs(m.desliz)/desplaz, 1)
}

func (m *Modelo) volcarContenido() {
	off := 0
	interior := m.anchoCont
	extra := 0
	if interior >= anchoMinDesliz {
		extra = int(desplaz)
		off = int(math.Round(m.desliz))
	}
	pre := strings.Repeat(" ", max(m.margen+extra+off, 0))
	p := m.progreso()
	contenido := m.contenido[m.sec]
	if m.sec == 0 && p < 1 {
		// Durante la transición, el retrato se va disolviendo hacia visible.
		contenido = sobreMi(m.cv, m.e, m.anchoInterior, p)
	}
	lineas := strings.Split(contenido, "\n")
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
			m.introProg, m.introVel = m.muelleIntro.Update(m.introProg, m.introVel, 1)
			if m.introProg > 0.995 {
				m.introPausa += dt
				if m.introPausa > pausaIntro {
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
		case "r", "R":
			m.rotarTema()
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
