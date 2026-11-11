package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Fuente de bloques de 3×3 para el rótulo grande.
var fuente = map[rune][3]string{
	'A': {"█▀█", "█▀█", "▀ ▀"},
	'B': {"█▀▄", "█▀▄", "▀▀ "},
	'C': {"█▀▀", "█  ", "▀▀▀"},
	'D': {"█▀▄", "█ █", "▀▀ "},
	'E': {"█▀▀", "█▀ ", "▀▀▀"},
	'F': {"█▀▀", "█▀ ", "▀  "},
	'G': {"█▀▀", "█ ▄", "▀▀▀"},
	'H': {"█ █", "█▀█", "▀ ▀"},
	'I': {"▀█▀", " █ ", "▀▀▀"},
	'J': {"  █", "▄ █", "▀▀▀"},
	'L': {"█  ", "█  ", "▀▀▀"},
	'M': {"█▄█", "█ █", "▀ ▀"},
	'N': {"█▀▄", "█ █", "▀ ▀"},
	'O': {"█▀█", "█ █", "▀▀▀"},
	'P': {"█▀█", "█▀▀", "▀  "},
	'R': {"█▀█", "█▀▄", "▀ ▀"},
	'S': {"█▀▀", "▀▀█", "▀▀▀"},
	'T': {"▀█▀", " █ ", " ▀ "},
	'U': {"█ █", "█ █", "▀▀▀"},
	'V': {"█ █", "█ █", " ▀ "},
	'Y': {"█ █", " █ ", " ▀ "},
	'Z': {"▀▀█", "▄▀ ", "▀▀▀"},
}

// rotulo convierte texto en las 3 líneas del rótulo. Devuelve nil si
// alguna letra no está en la fuente.
func rotulo(texto string) []string {
	lineas := make([]string, 3)
	for i, ch := range strings.ToUpper(quitarTildes(texto)) {
		if ch == ' ' {
			for f := range lineas {
				lineas[f] += "  "
			}
			continue
		}
		g, ok := fuente[ch]
		if !ok {
			return nil
		}
		for f := range lineas {
			if i > 0 {
				lineas[f] += " "
			}
			lineas[f] += g[f]
		}
	}
	return lineas
}

func quitarTildes(s string) string {
	return strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u",
		"Á", "A", "É", "E", "Í", "I", "Ó", "O", "Ú", "U", "ñ", "n", "Ñ", "N").Replace(s)
}

// pintarRotulo colorea el rótulo por columnas. revelado (0..1) controla
// cuántas columnas se ven; en el borde del barrido hay un destello blanco.
func (e estilos) pintarRotulo(lineas []string, fase, revelado float64) string {
	ancho := 0
	for _, l := range lineas {
		if w := len([]rune(l)); w > ancho {
			ancho = w
		}
	}
	borde := revelado * float64(ancho+4)
	blanco := e.r.NewStyle().Foreground(lipgloss.Color(e.tema.Brillante)).Bold(true)
	out := make([]string, len(lineas))
	for f, l := range lineas {
		var b strings.Builder
		for col, ch := range []rune(l) {
			x := float64(col)
			switch {
			case ch == ' ':
				b.WriteRune(' ')
			case x > borde:
				b.WriteRune(' ')
			case borde-x < 2 && revelado < 1:
				b.WriteString(blanco.Render(string(ch)))
			default:
				c := e.degradado(fase + x/float64(ancho)*0.6)
				b.WriteString(e.r.NewStyle().Foreground(lipgloss.Color(c.Hex())).Render(string(ch)))
			}
		}
		out[f] = b.String()
	}
	return strings.Join(out, "\n")
}
