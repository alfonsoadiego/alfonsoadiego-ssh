package tui

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
)

// Este fichero pinta: la intro, la cabecera con las pestañas, el
// contenido y el pie. No cambia el estado, solo lo lee.

// View pinta la pantalla. Delante va la secuencia OSC 11 que pone el fondo
// de la terminal del color del tema; es invisible y las terminales que no la
// entienden la ignoran.
func (m Modelo) View() string {
	return fijarFondo(m.e.tema.Fondo) + m.vista()
}

func (m Modelo) vista() string {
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
		col := m.e.paradaTenue().BlendLuv(m.e.paradaBrillante(), v).Clamped()
		b.WriteString(m.e.r.NewStyle().Foreground(lipgloss.Color(col.Hex())).Render(simbolo))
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
		cursor = m.e.secundario.Render("▌")
	}
	bloque = append(bloque, "", m.e.texto.Render(string(tit[:n]))+cursor, "", "")
	if m.introProg > 0.9 {
		bloque = append(bloque, m.e.tenue.Render(m.tx.Pulsa))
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
	tx := m.tx
	ayuda := k("←→") + d(" "+tx.Seccion+"  ") + k("↑↓") + d(" "+tx.Desplazar+"  ") + k("1-4") + d(" "+tx.Ir+"  ") +
		k("r") + d(" "+tx.Tema+"  ") + k("i") + d(" "+tx.Idioma+"  ") + k("q") + d(" "+tx.Salir)
	if m.anchoCont < 70 {
		ayuda = k("←→") + d(" ") + k("↑↓") + d(" ") + k("r") + d(" "+tx.Tema+" ") + k("i") + d(" "+tx.Idioma+" ") + k("q") + d(" "+tx.Salir)
	}
	queda := time.Until(m.fin).Round(time.Second)
	if queda < 0 {
		queda = 0
	}
	der := d(fmt.Sprintf("⏱ %d:%02d", int(queda.Minutes()), int(queda.Seconds())%60))
	if time.Now().Before(m.avisoHasta) {
		der = m.e.acento.Render("◆ "+m.aviso) + d("  ") + der
	}
	if m.vp.TotalLineCount() > m.vp.Height {
		der = m.e.terciario.Render(fmt.Sprintf("%3.0f%%", m.vp.ScrollPercent()*100)) + d("  ") + der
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
