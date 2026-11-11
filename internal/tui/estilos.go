package tui

import (
	"math"
	"strings"

	"github.com/charmbracelet/lipgloss"
	colorful "github.com/lucasb-eyer/go-colorful"
)

// Paradas del degradado: turquesa → índigo → violeta → rosa.
var paradas = func() []colorful.Color {
	hex := []string{"#5EEAD4", "#818CF8", "#C084FC", "#F472B6", "#FBBF24"}
	cs := make([]colorful.Color, len(hex))
	for i, h := range hex {
		cs[i], _ = colorful.Hex(h)
	}
	return cs
}()

// degradado devuelve el color en t (cualquier real); da la vuelta sin saltos.
func degradado(t float64) colorful.Color {
	t = t - math.Floor(t)
	t = 1 - math.Abs(2*t-1) // ida y vuelta: 0→1→0
	pos := t * float64(len(paradas)-1)
	i := int(pos)
	if i >= len(paradas)-1 {
		return paradas[len(paradas)-1]
	}
	return paradas[i].BlendLuv(paradas[i+1], pos-float64(i)).Clamped()
}

type estilos struct {
	r        *lipgloss.Renderer
	texto    lipgloss.Style
	tenue    lipgloss.Style
	acento   lipgloss.Style
	rosa     lipgloss.Style
	cian     lipgloss.Style
	negrita  lipgloss.Style
	lema     lipgloss.Style
	tecla    lipgloss.Style
	pastilla lipgloss.Style
}

func nuevosEstilos(r *lipgloss.Renderer) estilos {
	c := func(claro, oscuro string) lipgloss.AdaptiveColor {
		return lipgloss.AdaptiveColor{Light: claro, Dark: oscuro}
	}
	return estilos{
		r:        r,
		texto:    r.NewStyle().Foreground(c("#1F2937", "#E5E7EB")),
		tenue:    r.NewStyle().Foreground(c("#6B7280", "#7C8196")),
		acento:   r.NewStyle().Foreground(c("#6D28D9", "#A78BFA")).Bold(true),
		rosa:     r.NewStyle().Foreground(c("#BE185D", "#F472B6")),
		cian:     r.NewStyle().Foreground(c("#0F766E", "#5EEAD4")),
		negrita:  r.NewStyle().Foreground(c("#111827", "#F9FAFB")).Bold(true),
		lema:     r.NewStyle().Foreground(c("#BE185D", "#F9A8D4")).Italic(true),
		tecla:    r.NewStyle().Foreground(c("#6D28D9", "#C4B5FD")).Bold(true),
		pastilla: r.NewStyle().Foreground(lipgloss.Color("#111827")).Padding(0, 1),
	}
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
		st := e.r.NewStyle().Foreground(lipgloss.Color(degradado(fase + float64(i)*paso).Hex()))
		if negrita {
			st = st.Bold(true)
		}
		b.WriteString(st.Render(string(ch)))
		i++
	}
	return b.String()
}

// pastillas pinta etiquetas con fondo de color y las reparte en líneas de ancho máximo.
func (e estilos) pastillas(items []string, ancho int) string {
	var lineas []string
	actual, w := "", 0
	for i, it := range items {
		col := degradado(float64(i) * 0.09)
		p := e.pastilla.Background(lipgloss.Color(col.Hex())).Render(it)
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
