package tui

// Temas de color, inspirados en los temas de Omarchy
// (/usr/share/omarchy/themes/*/colors.toml). Solo oscuros: el fondo se pide
// a la terminal con OSC 11 y, si no lo soporta, el texto claro sigue
// leyéndose sobre el fondo oscuro habitual.
//
// El degradado usa solo tres tonos del propio tema, para que el conjunto
// sea sobrio y no un arcoíris.
type Tema struct {
	Nombre     string
	Fondo      string   // fondo de la terminal
	Superficie string   // fondo de las etiquetas
	Texto      string   // texto normal
	Brillante  string   // títulos y nombres
	Tenue      string   // texto secundario, bordes discretos
	Acento     string   // color principal del tema
	Secundario string   // empresas, lema
	Terciario  string   // logros, enlaces
	Degradado  []string // 3 tonos para el nombre y los subrayados
}

// Temas disponibles; el primero es el de por defecto. Se rota con «r».
var Temas = []Tema{
	{
		Nombre: "Catppuccin", Fondo: "#1e1e2e", Superficie: "#313244",
		Texto: "#cdd6f4", Brillante: "#f5e0dc", Tenue: "#7f849c",
		Acento: "#89b4fa", Secundario: "#cba6f7", Terciario: "#94e2d5",
		Degradado: []string{"#89b4fa", "#b4befe", "#cba6f7"},
	},
	{
		Nombre: "Tokyo Night", Fondo: "#1a1b26", Superficie: "#292e42",
		Texto: "#a9b1d6", Brillante: "#c0caf5", Tenue: "#565f89",
		Acento: "#7aa2f7", Secundario: "#bb9af7", Terciario: "#7dcfff",
		Degradado: []string{"#7aa2f7", "#7dcfff", "#bb9af7"},
	},
	{
		Nombre: "Nord", Fondo: "#2e3440", Superficie: "#3b4252",
		Texto: "#d8dee9", Brillante: "#eceff4", Tenue: "#616e88",
		Acento: "#88c0d0", Secundario: "#b48ead", Terciario: "#a3be8c",
		Degradado: []string{"#8fbcbb", "#88c0d0", "#81a1c1"},
	},
	{
		Nombre: "Gruvbox", Fondo: "#282828", Superficie: "#3c3836",
		Texto: "#d4be98", Brillante: "#ddc7a1", Tenue: "#928374",
		Acento: "#d8a657", Secundario: "#e78a4e", Terciario: "#89b482",
		Degradado: []string{"#d8a657", "#e78a4e", "#ea6962"},
	},
	{
		Nombre: "Kanagawa", Fondo: "#1f1f28", Superficie: "#2a2a37",
		Texto: "#dcd7ba", Brillante: "#e6e0c2", Tenue: "#727169",
		Acento: "#7e9cd8", Secundario: "#957fb8", Terciario: "#7fb4ca",
		Degradado: []string{"#7e9cd8", "#7fb4ca", "#957fb8"},
	},
	{
		Nombre: "Everforest", Fondo: "#2d353b", Superficie: "#3d484d",
		Texto: "#d3c6aa", Brillante: "#e0d6bd", Tenue: "#859289",
		Acento: "#a7c080", Secundario: "#d699b6", Terciario: "#83c092",
		Degradado: []string{"#a7c080", "#83c092", "#7fbbb3"},
	},
	{
		Nombre: "Rosé Pine", Fondo: "#191724", Superficie: "#26233a",
		Texto: "#e0def4", Brillante: "#f2f0ff", Tenue: "#6e6a86",
		Acento: "#ebbcba", Secundario: "#c4a7e7", Terciario: "#9ccfd8",
		Degradado: []string{"#ebbcba", "#c4a7e7", "#9ccfd8"},
	},
}

// Secuencias para pintar el fondo de la terminal y devolverlo a su color.
func fijarFondo(hex string) string { return "\x1b]11;" + hex + "\x1b\\" }

// RestaurarFondo devuelve el fondo de la terminal a su color original.
const RestaurarFondo = "\x1b]111\x1b\\"
