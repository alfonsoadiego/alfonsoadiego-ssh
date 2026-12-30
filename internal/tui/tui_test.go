package tui

import (
	"io"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"

	"github.com/alfonsoadiego/alfonsoadiego-ssh/internal/cv"
)

func cvPrueba() *cv.CV {
	return &cv.CV{
		Nombre:  "Alfonso Adiego",
		Titular: "Arquitecto de software",
		Lema:    "Un lema",
		SobreMi: cv.SobreMi{Parrafos: []string{"Párrafo de prueba."}, Habilidades: []string{"Java", "Go", "Kubernetes"}},
		Experiencia: []cv.Puesto{{Puesto: "Arquitecto", Empresa: "ACME", Periodo: "2020 – hoy",
			Descripcion: "Diseño.", Logros: []string{"Logro"}, Tecnologias: []string{"Java"}}},
		Formacion:      []cv.Estudio{{Titulo: "Ingeniería", Centro: "Universidad", Periodo: "2010"}},
		ProyectosIntro: "Entradilla de proyectos.",
		Proyectos:      []cv.Proyecto{{Nombre: "Proyecto A", Descripcion: "Uno."}, {Nombre: "Proyecto B", Descripcion: "Dos."}},
		Contacto: cv.Contacto{Intro: "Hola.", Enlaces: []cv.Enlace{
			{Etiqueta: "Correo", Valor: "a@b.es", URL: "mailto:a@b.es"}}},
	}
}

func renderer() *lipgloss.Renderer {
	r := lipgloss.NewRenderer(io.Discard)
	r.SetColorProfile(termenv.TrueColor)
	return r
}

// cvsPrueba tiene el mismo CV en los dos idiomas salvo el primer párrafo.
func cvsPrueba() map[string]*cv.CV {
	en, es := cvPrueba(), cvPrueba()
	en.SobreMi.Parrafos = []string{"Test paragraph."}
	return map[string]*cv.CV{"en": en, "es": es}
}

// nuevoModelo arranca en español: los tests de abajo comprueban textos en
// español; los de idioma arrancan aparte.
func nuevoModelo(t *testing.T, ancho, alto int) (Modelo, *Estado) {
	t.Helper()
	est := &Estado{}
	return Nuevo(cvsPrueba(), "es", renderer(), ancho, alto, time.Hour, time.Hour, est), est
}

// pulsar envía una tecla al modelo y devuelve el modelo y el comando.
func pulsar(m Modelo, tecla string) (Modelo, tea.Cmd) {
	var msg tea.KeyMsg
	switch tecla {
	case "right":
		msg = tea.KeyMsg{Type: tea.KeyRight}
	case "left":
		msg = tea.KeyMsg{Type: tea.KeyLeft}
	case "enter":
		msg = tea.KeyMsg{Type: tea.KeyEnter}
	default:
		msg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(tecla)}
	}
	nm, cmd := m.Update(msg)
	return nm.(Modelo), cmd
}

// asentar avanza fotogramas hasta que terminan las animaciones.
func asentar(m Modelo) Modelo {
	t := time.Now()
	for i := 0; i < 300 && m.animando(); i++ {
		t = t.Add(time.Second / fpsAnim)
		nm, _ := m.Update(tickMsg(t))
		m = nm.(Modelo)
	}
	return m
}

func esQuit(cmd tea.Cmd) bool {
	if cmd == nil {
		return false
	}
	_, ok := cmd().(tea.QuitMsg)
	return ok
}

// ---------- rótulo, degradado y estilos ----------

func TestRotulo(t *testing.T) {
	r := rotulo("Adiego")
	if len(r) != 3 {
		t.Fatalf("el rótulo debe tener 3 líneas, tiene %d", len(r))
	}
	// 6 letras de 3 columnas + 5 separadores.
	if w := len([]rune(r[0])); w != 6*3+5 {
		t.Errorf("ancho = %d", w)
	}
	if rotulo("Ñandú") == nil {
		t.Error("las tildes y la ñ deberían convertirse a letras de la fuente")
	}
	if rotulo("K2") != nil {
		t.Error("con letras fuera de la fuente debe devolver nil")
	}
}

func TestDegradadoEsCiclico(t *testing.T) {
	e := nuevosEstilos(renderer(), Temas[0])
	for _, x := range []float64{0, 0.13, 0.5, 0.77} {
		if a, b := e.degradado(x).Hex(), e.degradado(x+1).Hex(); a != b {
			t.Errorf("degradado(%v)=%s y degradado(%v+1)=%s deberían coincidir", x, a, x, b)
		}
	}
	if got := e.degradado(0).Hex(); got != Temas[0].Degradado[0] {
		t.Errorf("degradado(0) = %s, se esperaba el primer tono del tema %s", got, Temas[0].Degradado[0])
	}
}

func TestPastillasRespetanElAncho(t *testing.T) {
	e := nuevosEstilos(renderer(), Temas[0])
	items := []string{"Java", "Spring Boot", "Maven", "DDD", "TDD", "Microservicios", "Kubernetes"}
	for _, ancho := range []int{20, 35, 80} {
		for _, l := range strings.Split(e.pastillas(items, ancho), "\n") {
			if w := lipgloss.Width(l); w > ancho {
				t.Errorf("ancho %d: línea de %d columnas", ancho, w)
			}
		}
	}
}

func TestEnlaceOSC8(t *testing.T) {
	got := enlace("https://x.es", "x")
	if !strings.HasPrefix(got, "\x1b]8;;https://x.es\x1b\\") || ansi.Strip(got) != "x" {
		t.Errorf("enlace mal formado: %q", got)
	}
	if enlace("", "solo texto") != "solo texto" {
		t.Error("sin URL debe devolver el texto tal cual")
	}
}

func TestTemasCompletos(t *testing.T) {
	if Temas[0].Nombre != "Catppuccin" {
		t.Errorf("el tema por defecto debe ser Catppuccin, es %s", Temas[0].Nombre)
	}
	for _, tm := range Temas {
		for nombre, c := range map[string]string{"Fondo": tm.Fondo, "Texto": tm.Texto, "Acento": tm.Acento,
			"Tenue": tm.Tenue, "Superficie": tm.Superficie, "Brillante": tm.Brillante} {
			if !strings.HasPrefix(c, "#") || len(c) != 7 {
				t.Errorf("%s: %s = %q no es un color #rrggbb", tm.Nombre, nombre, c)
			}
		}
		if len(tm.Degradado) < 2 {
			t.Errorf("%s: el degradado necesita al menos 2 tonos", tm.Nombre)
		}
	}
}

// ---------- modelo ----------

func TestIntroYEntrada(t *testing.T) {
	m, _ := nuevoModelo(t, 100, 30)
	if !m.EnIntro() {
		t.Fatal("debe empezar en la intro")
	}
	if !strings.Contains(ansi.Strip(m.View()), "█") {
		t.Error("la intro debería pintar el rótulo")
	}
	m, _ = pulsar(m, "enter")
	if m.EnIntro() {
		t.Error("cualquier tecla debería saltar la intro")
	}
}

func TestLaIntroTerminaSola(t *testing.T) {
	m, _ := nuevoModelo(t, 100, 30)
	ahora := time.Now()
	for i := 0; i < 30*10 && m.EnIntro(); i++ {
		ahora = ahora.Add(time.Second / fpsAnim)
		nm, _ := m.Update(tickMsg(ahora))
		m = nm.(Modelo)
	}
	if m.EnIntro() {
		t.Error("la intro debería acabar sola en unos segundos")
	}
}

func TestNavegacion(t *testing.T) {
	m, _ := nuevoModelo(t, 100, 30)
	m, _ = pulsar(m, "enter")
	pasos := []struct {
		tecla string
		sec   int
	}{
		{"right", 1}, {"l", 2}, {"right", 3}, {"right", 0}, // da la vuelta
		{"left", 3}, {"h", 2}, {"1", 0}, {"4", 3}, {"9", 3}, // 9 no existe
	}
	for _, p := range pasos {
		m, _ = pulsar(m, p.tecla)
		if m.Seccion() != p.sec {
			t.Fatalf("tras %q: sección %d, se esperaba %d", p.tecla, m.Seccion(), p.sec)
		}
	}
}

func TestContenidoDeCadaSeccion(t *testing.T) {
	m, _ := nuevoModelo(t, 120, 50)
	m, _ = pulsar(m, "enter")
	esperado := map[string]string{"1": "Párrafo de prueba.", "2": "Universidad", "3": "Entradilla de proyectos.", "4": "a@b.es"}
	for tecla, texto := range esperado {
		m, _ = pulsar(m, tecla)
		m = asentar(m)
		if v := ansi.Strip(m.View()); !strings.Contains(v, texto) {
			t.Errorf("sección %s: no aparece %q", tecla, texto)
		}
	}
}

func TestTransicionSeAsienta(t *testing.T) {
	m, _ := nuevoModelo(t, 100, 30)
	m, _ = pulsar(m, "enter")
	m = asentar(m)
	m, _ = pulsar(m, "right")
	if !m.animando() {
		t.Fatal("cambiar de sección debería arrancar una animación")
	}
	m = asentar(m)
	if m.animando() {
		t.Error("la animación no se asienta")
	}
	x, w := m.posTab(1)
	if abs(m.tabX-x) > 0.5 || abs(m.tabW-w) > 0.5 {
		t.Errorf("subrayado en x=%.1f w=%.1f, se esperaba x=%.0f w=%.0f", m.tabX, m.tabW, x, w)
	}
}

func abs(f float64) float64 {
	if f < 0 {
		return -f
	}
	return f
}

func TestRotarTema(t *testing.T) {
	m, est := nuevoModelo(t, 100, 30)
	m, _ = pulsar(m, "enter")
	if m.Tema().Nombre != "Catppuccin" || est.Tema.Nombre != "Catppuccin" {
		t.Fatal("debe empezar en Catppuccin")
	}
	vistos := map[string]bool{}
	for range Temas {
		vistos[m.Tema().Nombre] = true
		m, _ = pulsar(m, "r")
	}
	if len(vistos) != len(Temas) || m.Tema().Nombre != "Catppuccin" {
		t.Errorf("la r debería recorrer los %d temas y volver al primero", len(Temas))
	}
	m, _ = pulsar(m, "r")
	if est.Tema.Nombre != Temas[1].Nombre {
		t.Error("el Estado compartido debe reflejar el tema activo")
	}
	if !strings.Contains(ansi.Strip(m.View()), "tema "+Temas[1].Nombre) {
		t.Error("debería avisar del tema nuevo en el pie")
	}
}

func TestViewFijaElFondoDelTema(t *testing.T) {
	m, _ := nuevoModelo(t, 100, 30)
	if !strings.HasPrefix(m.View(), fijarFondo(Temas[0].Fondo)) {
		t.Error("la vista debe empezar pidiendo el fondo del tema (OSC 11)")
	}
}

func TestSalir(t *testing.T) {
	for _, tecla := range []string{"q", "esc", "ctrl+c"} {
		m, _ := nuevoModelo(t, 100, 30)
		var cmd tea.Cmd
		switch tecla {
		case "esc":
			_, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
		case "ctrl+c":
			_, cmd = m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
		default:
			_, cmd = pulsar(m, tecla)
		}
		if !esQuit(cmd) {
			t.Errorf("%s debería salir", tecla)
		}
	}
}

func TestCierrePorTiempoEInactividad(t *testing.T) {
	casos := map[string]struct{ duracion, inactividad time.Duration }{
		"duración máxima": {time.Millisecond, time.Hour},
		"inactividad":     {time.Hour, time.Millisecond},
	}
	for nombre, c := range casos {
		t.Run(nombre, func(t *testing.T) {
			est := &Estado{}
			m := Nuevo(cvsPrueba(), "es", renderer(), 100, 30, c.duracion, c.inactividad, est)
			_, cmd := m.Update(tickMsg(time.Now().Add(time.Second)))
			if !esQuit(cmd) || !est.PorTiempo {
				t.Error("debería cerrar la sesión y marcarla como cerrada por tiempo")
			}
		})
	}
}

func TestSeAdaptaAlTamano(t *testing.T) {
	m, _ := nuevoModelo(t, 120, 40)
	if !m.usaRotulo() {
		t.Error("con 120×40 debería caber el rótulo grande")
	}
	nm, _ := m.Update(tea.WindowSizeMsg{Width: 48, Height: 20})
	m = nm.(Modelo)
	m, _ = pulsar(m, "enter")
	m = asentar(m)
	if m.usaRotulo() {
		t.Error("con 48×20 no cabe el rótulo grande")
	}
	v := ansi.Strip(m.View())
	if !strings.Contains(v, "1 Yo") {
		t.Error("en terminales estrechas las pestañas usan nombres cortos")
	}
	if n := len(strings.Split(v, "\n")); n > 20 {
		t.Errorf("la vista ocupa %d líneas en una terminal de 20", n)
	}
	for i, l := range strings.Split(v, "\n") {
		if w := lipgloss.Width(l); w > 48 {
			t.Errorf("línea %d de %d columnas en una terminal de 48", i, w)
		}
	}
}

func TestTamanoMinusculoNoRompe(t *testing.T) {
	m, _ := nuevoModelo(t, 1, 1)
	m, _ = pulsar(m, "enter")
	for _, tecla := range []string{"right", "right", "r", "j", "k"} {
		m, _ = pulsar(m, tecla)
	}
	_ = asentar(m).View()
}

func TestIdiomaPorDefectoYRotacion(t *testing.T) {
	est := &Estado{}
	m := Nuevo(cvsPrueba(), "", renderer(), 120, 40, time.Hour, time.Hour, est)
	m, _ = pulsar(m, "enter")
	m = asentar(m)
	if m.Idioma() != "en" || est.Idioma != "en" {
		t.Fatalf("sin idioma debe arrancar en inglés; está en %q", m.Idioma())
	}
	v := ansi.Strip(m.View())
	if !strings.Contains(v, "1 About") || !strings.Contains(v, "Test paragraph.") || !strings.Contains(v, "quit") {
		t.Error("la interfaz y el contenido deberían estar en inglés")
	}

	m, _ = pulsar(m, "i")
	m = asentar(m)
	if m.Idioma() != "es" || est.Idioma != "es" {
		t.Fatalf("la i debería pasar a español; está en %q", m.Idioma())
	}
	v = ansi.Strip(m.View())
	if !strings.Contains(v, "1 Sobre mí") || !strings.Contains(v, "Párrafo de prueba.") || !strings.Contains(v, "salir") {
		t.Error("la interfaz y el contenido deberían estar en español")
	}
	if !strings.Contains(v, "Español") {
		t.Error("debería avisar del idioma nuevo en el pie")
	}

	m, _ = pulsar(m, "i")
	if m.Idioma() != "en" {
		t.Error("otra i debería volver al inglés")
	}
}

func TestIdiomaDesconocidoCaeEnIngles(t *testing.T) {
	m := Nuevo(cvsPrueba(), "fr", renderer(), 100, 30, time.Hour, time.Hour, &Estado{})
	if m.Idioma() != "en" {
		t.Errorf("idioma = %q", m.Idioma())
	}
}

// ---------- desplazamiento ----------

// modeloLargo tiene en Proyectos mucho más contenido del que cabe en pantalla.
func modeloLargo(t *testing.T) Modelo {
	t.Helper()
	cvs := cvsPrueba()
	for _, c := range cvs {
		for range 20 {
			c.Proyectos = append(c.Proyectos, cv.Proyecto{Nombre: "Relleno", Descripcion: "Texto."})
		}
		c.Proyectos = append(c.Proyectos, cv.Proyecto{Nombre: "Último proyecto", Descripcion: "Fin."})
	}
	m := Nuevo(cvs, "es", renderer(), 120, 40, time.Hour, time.Hour, &Estado{})
	m, _ = pulsar(m, "enter")
	return asentar(m)
}

func TestAlBajarSeVeElFinal(t *testing.T) {
	m := modeloLargo(t)
	m, _ = pulsar(m, "3")
	m = asentar(m)
	for range 200 {
		m, _ = pulsar(m, "j")
	}
	if !strings.Contains(ansi.Strip(m.View()), "Último proyecto") {
		t.Error("al bajar hasta el final con j debería verse el último proyecto")
	}
}

func TestAlBajarDuranteLaAnimacionHayContenido(t *testing.T) {
	m := modeloLargo(t)
	m, _ = pulsar(m, "3")
	nm, _ := m.Update(tickMsg(time.Now()))
	m = nm.(Modelo)
	m, _ = pulsar(m, "G")
	m = asentar(m)
	if !strings.Contains(ansi.Strip(m.View()), "Último proyecto") {
		t.Error("saltar al final a media animación no debería dejar la pantalla vacía")
	}
}
