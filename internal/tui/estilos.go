package tui

import (
	"math"
	"strings"

	"github.com/charmbracelet/lipgloss"
	colorful "github.com/lucasb-eyer/go-colorful"
)

// estilos son los colores del tema activo ya convertidos en estilos de
// Lip Gloss para el renderer de la sesión.
type estilos struct {
	r          *lipgloss.Renderer
	tema       Tema
	paradas    []colorful.Color // tonos del degradado
	texto      lipgloss.Style
	tenue      lipgloss.Style
	acento     lipgloss.Style
	secundario lipgloss.Style
	terciario  lipgloss.Style
	negrita    lipgloss.Style
	lema       lipgloss.Style
	tecla      lipgloss.Style
	pastilla   lipgloss.Style
}

func nuevosEstilos(r *lipgloss.Renderer, t Tema) estilos {
	c := func(hex string) lipgloss.Color { return lipgloss.Color(hex) }
	e := estilos{
		r:          r,
		tema:       t,
		texto:      r.NewStyle().Foreground(c(t.Texto)),
		tenue:      r.NewStyle().Foreground(c(t.Tenue)),
		acento:     r.NewStyle().Foreground(c(t.Acento)).Bold(true),
		secundario: r.NewStyle().Foreground(c(t.Secundario)),
		terciario:  r.NewStyle().Foreground(c(t.Terciario)),
		negrita:    r.NewStyle().Foreground(c(t.Brillante)).Bold(true),
		lema:       r.NewStyle().Foreground(c(t.Secundario)).Italic(true),
		tecla:      r.NewStyle().Foreground(c(t.Acento)).Bold(true),
		pastilla:   r.NewStyle().Background(c(t.Superficie)).Padding(0, 1),
	}
	for _, h := range t.Degradado {
		col, _ := colorful.Hex(h)
		e.paradas = append(e.paradas, col)
	}
	return e
}

// degradado devuelve el color del tema en t (cualquier real). Va y vuelve
// (0→1→0), así que avanzar t en bucle no produce saltos.
func (e estilos) degradado(t float64) colorful.Color {
	t = t - math.Floor(t)
	t = 1 - math.Abs(2*t-1)
	pos := t * float64(len(e.paradas)-1)
	i := int(pos)
	if i >= len(e.paradas)-1 {
		return e.paradas[len(e.paradas)-1]
	}
	return e.paradas[i].BlendLuv(e.paradas[i+1], pos-float64(i)).Clamped()
}

// paradaTenue y paradaBrillante son los extremos del parpadeo de las estrellas.
func (e estilos) paradaTenue() colorful.Color {
	c, _ := colorful.Hex(e.tema.Tenue)
	return c
}

func (e estilos) paradaBrillante() colorful.Color {
	c, _ := colorful.Hex(e.tema.Brillante)
	return c
}

// grad pinta s letra a letra con el degradado, empezando en fase.
func (e estilos) grad(s string, fase, paso float64, negrita bool) string {
	var b strings.Builder
	i := 0
	for _, ch := range s {
		if ch == ' ' {
			b.WriteRune(ch)
			i++
			continue
		}
		st := e.r.NewStyle().Foreground(lipgloss.Color(e.degradado(fase + float64(i)*paso).Hex()))
		if negrita {
			st = st.Bold(true)
		}
		b.WriteString(st.Render(string(ch)))
		i++
	}
	return b.String()
}

// pastillas pinta etiquetas sobre el fondo de superficie del tema y las reparte en líneas de ancho máximo.
func (e estilos) pastillas(items []string, ancho int) string {
	var lineas []string
	actual, w := "", 0
	for i, it := range items {
		col := e.degradado(float64(i) * 0.15)
		p := e.pastilla.Foreground(lipgloss.Color(col.Hex())).Render(it)
		pw := lipgloss.Width(p)
		if w > 0 && w+1+pw > ancho {
			lineas = append(lineas, actual)
			actual, w = "", 0
		}
		if w > 0 {
			actual += " "
			w++
		}
		actual += p
		w += pw
	}
	if actual != "" {
		lineas = append(lineas, actual)
	}
	return strings.Join(lineas, "\n")
}

// enlace envuelve texto en un hipervínculo OSC 8 (clic en terminales que lo soportan).
func enlace(url, texto string) string {
	if url == "" {
		return texto
	}
	return "\x1b]8;;" + url + "\x1b\\" + texto + "\x1b]8;;\x1b\\"
}
