package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/alfonsoadiego/alfonsoadiego-ssh/internal/cv"
)

var nombresSecciones = []string{"Sobre mí", "Experiencia", "Proyectos", "Contacto"}
var nombresCortos = []string{"Yo", "Exp.", "Proy.", "Contacto"}

func (e estilos) titulo(s string) string {
	return e.acento.Render("◆ ") + e.grad(strings.ToUpper(s), 0.1, 0.035, true)
}

func (e estilos) parrafo(s string, ancho int) string {
	return e.texto.Width(ancho).Render(strings.TrimSpace(s))
}

// prefijar antepone pre a cada línea de bloque.
func prefijar(bloque, pre string) string {
	ls := strings.Split(bloque, "\n")
	for i := range ls {
		ls[i] = pre + ls[i]
	}
	return strings.Join(ls, "\n")
}

func renderSeccion(i int, c *cv.CV, e estilos, ancho int) string {
	switch i {
	case 0:
		return sobreMi(c, e, ancho, 1)
	case 1:
		return experiencia(c, e, ancho)
	case 2:
		return proyectos(c, e, ancho)
	default:
		return contacto(c, e, ancho)
	}
}

// sobreMi pone el retrato pixelado a la izquierda del texto si cabe, o
// encima si la terminal es estrecha. revelado (0..1) es la fracción de
// píxeles del retrato ya visibles (para la transición de entrada).
func sobreMi(c *cv.CV, e estilos, ancho int, revelado float64) string {
	const hueco = 3
	conRetrato := AnchoRetrato() > 0 && ancho >= 30
	alLado := conRetrato && ancho-AnchoRetrato()-hueco >= 40

	anchoTexto := ancho
	if alLado {
		anchoTexto = ancho - AnchoRetrato() - hueco
	}
	var texto []string
	if c.Lema != "" {
		texto = append(texto, e.lema.Width(anchoTexto).Render("❝ "+c.Lema+" ❞"), "")
	}
	for i, p := range c.SobreMi.Parrafos {
		if i > 0 {
			texto = append(texto, "")
		}
		texto = append(texto, e.parrafo(p, anchoTexto))
	}
	cuerpo := strings.Join(texto, "\n")

	if conRetrato {
		pie := e.tenue.Width(AnchoRetrato()).Align(lipgloss.Center).Render("26×30 px de mí")
		foto := e.retrato(revelado) + "\n" + pie
		if alLado {
			cuerpo = lipgloss.JoinHorizontal(lipgloss.Top, foto, strings.Repeat(" ", hueco), cuerpo)
		} else {
			cuerpo = lipgloss.PlaceHorizontal(ancho, lipgloss.Center, foto) + "\n\n" + cuerpo
		}
	}

	b := []string{cuerpo}
	if len(c.SobreMi.Habilidades) > 0 {
		b = append(b, "", e.titulo("Habilidades"), "", e.pastillas(c.SobreMi.Habilidades, ancho))
	}
	return strings.Join(b, "\n")
}

func experiencia(c *cv.CV, e estilos, ancho int) string {
	barra := e.tenue.Render("│ ")
	var b []string
	for i, p := range c.Experiencia {
		punto := e.r.NewStyle().Foreground(lipgloss.Color(e.degradado(float64(i) * 0.2).Hex())).Render("● ")
		b = append(b, punto+e.negrita.Render(p.Puesto))
		var cuerpo []string
		cuerpo = append(cuerpo, e.secundario.Render(p.Empresa)+e.tenue.Render("  ·  "+p.Periodo))
		if p.Descripcion != "" {
			cuerpo = append(cuerpo, e.parrafo(p.Descripcion, ancho-2))
		}
		for _, l := range p.Logros {
			cuerpo = append(cuerpo, e.terciario.Render("▸ ")+e.texto.Width(ancho-4).Render(l))
		}
		if len(p.Tecnologias) > 0 {
			cuerpo = append(cuerpo, e.pastillas(p.Tecnologias, ancho-2))
		}
		b = append(b, prefijar(strings.Join(cuerpo, "\n"), barra))
		if i < len(c.Experiencia)-1 {
			b = append(b, e.tenue.Render("│"))
		}
	}
	if len(c.Formacion) > 0 {
		b = append(b, "", "", e.titulo("Formación"), "")
		for _, f := range c.Formacion {
			linea := e.terciario.Render("◇ ") + e.negrita.Render(f.Titulo)
			detalle := e.secundario.Render(f.Centro) + e.tenue.Render("  ·  "+f.Periodo)
			b = append(b, linea, "  "+detalle)
		}
	}
	return strings.Join(b, "\n")
}

func tarjeta(p cv.Proyecto, e estilos, ancho, alto, i int) string {
	borde := lipgloss.Color(e.degradado(0.15 + float64(i)*0.25).Hex())
	interior := ancho - 4
	partes := []string{
		e.negrita.Render(p.Nombre),
		"",
		e.parrafo(p.Descripcion, interior),
	}
	if len(p.Tecnologias) > 0 {
		partes = append(partes, "", e.pastillas(p.Tecnologias, interior))
	}
	if p.Enlace != "" {
		url := p.Enlace
		if !strings.HasPrefix(url, "http") {
			url = ""
		}
		partes = append(partes, "", e.terciario.Render("→ ")+enlace(url, e.terciario.Render(p.Enlace)))
	}
	st := e.r.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(borde).
		Padding(0, 1).Width(ancho - 2)
	if alto > 0 {
		st = st.Height(alto)
	}
	return st.Render(strings.Join(partes, "\n"))
}

func proyectos(c *cv.CV, e estilos, ancho int) string {
	var filas []string
	if ancho >= 76 {
		w := (ancho - 2) / 2
		for i := 0; i < len(c.Proyectos); i += 2 {
			if i+1 >= len(c.Proyectos) {
				filas = append(filas, tarjeta(c.Proyectos[i], e, w, 0, i))
				break
			}
			a := tarjeta(c.Proyectos[i], e, w, 0, i)
			z := tarjeta(c.Proyectos[i+1], e, w, 0, i+1)
			h := max(lipgloss.Height(a), lipgloss.Height(z)) - 2
			a = tarjeta(c.Proyectos[i], e, w, h, i)
			z = tarjeta(c.Proyectos[i+1], e, w, h, i+1)
			filas = append(filas, lipgloss.JoinHorizontal(lipgloss.Top, a, "  ", z))
		}
	} else {
		for i, p := range c.Proyectos {
			filas = append(filas, tarjeta(p, e, ancho, 0, i))
		}
	}
	return strings.Join(filas, "\n")
}

var iconos = map[string]string{
	"correo": "✉", "linkedin": "◆", "github": "◈", "twitter": "✦", "x": "✦", "web": "⌂",
}

func contacto(c *cv.CV, e estilos, ancho int) string {
	var b []string
	if c.Contacto.Intro != "" {
		b = append(b, e.parrafo(c.Contacto.Intro, ancho), "")
	}
	ancEtiqueta := 0
	for _, l := range c.Contacto.Enlaces {
		ancEtiqueta = max(ancEtiqueta, lipgloss.Width(l.Etiqueta))
	}
	for i, l := range c.Contacto.Enlaces {
		ico, ok := iconos[strings.ToLower(l.Etiqueta)]
		if !ok {
			ico = "•"
		}
		col := e.r.NewStyle().Foreground(lipgloss.Color(e.degradado(float64(i) * 0.15).Hex())).Bold(true)
		etq := e.acento.Width(ancEtiqueta + 2).Render(l.Etiqueta)
		b = append(b, "  "+col.Render(ico)+"  "+etq+enlace(l.URL, e.texto.Underline(true).Render(l.Valor)))
	}
	despedida := e.r.NewStyle().Border(lipgloss.DoubleBorder()).
		BorderForeground(lipgloss.Color(e.degradado(0.5).Hex())).Padding(0, 2).
		Render(e.grad("Gracias por pasarte por aquí", 0.0, 0.03, true) + "  " + e.secundario.Render("✦"))
	b = append(b, "", "", lipgloss.PlaceHorizontal(ancho, lipgloss.Center, despedida))
	return strings.Join(b, "\n")
}
