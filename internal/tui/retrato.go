package tui

import (
	"bytes"
	_ "embed"
	"image"
	"image/color"
	_ "image/png"
	"strings"

	"github.com/charmbracelet/lipgloss"
	colorful "github.com/lucasb-eyer/go-colorful"
)

// retrato.png es la foto de la web recortada a la cara, en gris y reducida a
// 26×30 píxeles con ImageMagick:
//
//	magick self.jpg -crop 330x370+165+70 +repage -colorspace Gray \
//	  -sigmoidal-contrast 5x50% -resize 26x30! -strip PNG8:retrato.png
//
//go:embed retrato.png
var retratoPNG []byte

// luz[y][x] es la luminosidad (0..1) de cada píxel del retrato.
var luz = cargarRetrato(retratoPNG)

func cargarRetrato(b []byte) [][]float64 {
	img, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		return nil
	}
	r := img.Bounds()
	out := make([][]float64, r.Dy())
	for y := range out {
		out[y] = make([]float64, r.Dx())
		for x := range out[y] {
			g := color.GrayModel.Convert(img.At(r.Min.X+x, r.Min.Y+y)).(color.Gray)
			out[y][x] = float64(g.Y) / 255
		}
	}
	return out
}

// AnchoRetrato es el ancho en columnas del retrato (un píxel por columna).
func AnchoRetrato() int {
	if len(luz) == 0 {
		return 0
	}
	return len(luz[0])
}

// rampa son los 5 tonos del tema con los que se pinta el retrato, de
// sombra a luz. Cuantizar a pocos tonos es lo que le da aire de pixel art.
func (e estilos) rampa() []string {
	t := e.tema
	a, _ := colorful.Hex(t.Acento)
	b, _ := colorful.Hex(t.Brillante)
	return []string{t.Superficie, t.Tenue, t.Acento, a.BlendLuv(b, 0.5).Clamped().Hex(), t.Brillante}
}

// aparece decide, de forma fija para cada píxel, en qué momento de la
// transición (0..1) se hace visible: así el retrato aparece «disuelto».
func aparece(x, y int) float64 {
	h := uint32(x*73856093) ^ uint32(y*19349663)
	h ^= h >> 13
	h *= 0x5bd1e995
	h ^= h >> 15
	return float64(h%1000) / 1000
}

// retrato pinta la imagen con medios bloques: cada carácter «▀» es dos
// píxeles, el de arriba en el color de la letra y el de abajo en el fondo.
// revelado (0..1) es la fracción de píxeles visibles.
func (e estilos) retrato(revelado float64) string {
	if len(luz) == 0 {
		return ""
	}
	rampa := e.rampa()
	tono := func(l float64) lipgloss.Color {
		i := int(l * float64(len(rampa)))
		return lipgloss.Color(rampa[min(i, len(rampa)-1)])
	}
	var filas []string
	for y := 0; y < len(luz); y += 2 {
		var b strings.Builder
		for x := range luz[y] {
			if aparece(x, y) > revelado {
				b.WriteByte(' ')
				continue
			}
			st := e.r.NewStyle().Foreground(tono(luz[y][x]))
			if y+1 < len(luz) {
				st = st.Background(tono(luz[y+1][x]))
			}
			b.WriteString(st.Render("▀"))
		}
		filas = append(filas, b.String())
	}
	return strings.Join(filas, "\n")
}
