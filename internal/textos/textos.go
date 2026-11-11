// Paquete textos reúne las frases de la interfaz en cada idioma. El
// contenido del CV va aparte, en cv.en.yaml y cv.es.yaml; aquí solo están
// las etiquetas, la ayuda y los mensajes de la propia app.
package textos

import "strings"

// Idiomas disponibles, en el orden en que se rotan con «i». El primero es
// el de por defecto.
var Idiomas = []string{"en", "es"}

type Textos struct {
	Nombre      string    // nombre del idioma, en ese idioma
	Secciones   [4]string // pestañas
	Cortos      [4]string // pestañas en terminales estrechas
	Habilidades string
	Formacion   string
	Gracias     string // recuadro final de Contacto
	Pulsa       string // invitación a entrar en la intro

	// Ayuda del pie.
	Seccion, Desplazar, Ir, Tema, Idioma, Salir string
	AvisoTema                                   string // «tema Nord»

	// Mensajes del servidor.
	Despedida, FinTiempo string

	// Versión en texto plano.
	PlanoHabilidades, PlanoAviso string
}

var porIdioma = map[string]Textos{
	"en": {
		Nombre:      "English",
		Secciones:   [4]string{"About", "Experience", "Projects", "Contact"},
		Cortos:      [4]string{"Me", "Exp.", "Proj.", "Contact"},
		Habilidades: "Skills",
		Formacion:   "Education",
		Gracias:     "Thanks for stopping by",
		Pulsa:       "press any key",
		Seccion:     "section", Desplazar: "scroll", Ir: "go", Tema: "theme", Idioma: "español", Salir: "quit",
		AvisoTema:        "theme",
		Despedida:        "✦ Thanks for stopping by. See you soon!",
		FinTiempo:        "⏱ Session time is up. Come back any time.",
		PlanoHabilidades: "Skills",
		PlanoAviso:       "Connect from an interactive terminal (ssh without -T) for the full-colour version.",
	},
	"es": {
		Nombre:      "Español",
		Secciones:   [4]string{"Sobre mí", "Experiencia", "Proyectos", "Contacto"},
		Cortos:      [4]string{"Yo", "Exp.", "Proy.", "Contacto"},
		Habilidades: "Habilidades",
		Formacion:   "Formación",
		Gracias:     "Gracias por pasarte por aquí",
		Pulsa:       "pulsa cualquier tecla",
		Seccion:     "sección", Desplazar: "desplazar", Ir: "ir", Tema: "tema", Idioma: "english", Salir: "salir",
		AvisoTema:        "tema",
		Despedida:        "✦ Gracias por pasarte. ¡Hasta pronto!",
		FinTiempo:        "⏱ Se ha acabado el tiempo de la sesión. Vuelve cuando quieras.",
		PlanoHabilidades: "Habilidades",
		PlanoAviso:       "Conéctate con una terminal interactiva (ssh sin -T) para ver la versión con colores.",
	},
}

// De devuelve los textos de un idioma; si no existe, los del de por defecto.
func De(idioma string) Textos {
	if t, ok := porIdioma[idioma]; ok {
		return t
	}
	return porIdioma[Idiomas[0]]
}

// Siguiente devuelve el idioma que sigue a idioma en la rotación.
func Siguiente(idioma string) string {
	for i, l := range Idiomas {
		if l == idioma {
			return Idiomas[(i+1)%len(Idiomas)]
		}
	}
	return Idiomas[0]
}

// Detectar elige idioma a partir del entorno que manda el cliente SSH
// (muchos clientes envían LANG por defecto). Español si la configuración
// regional empieza por «es»; si no, el de por defecto.
func Detectar(entorno []string) string {
	vals := map[string]string{}
	for _, kv := range entorno {
		if k, v, ok := strings.Cut(kv, "="); ok {
			vals[k] = v
		}
	}
	for _, k := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := vals[k]; v != "" && v != "C" && v != "POSIX" {
			if strings.HasPrefix(strings.ToLower(v), "es") {
				return "es"
			}
			return Idiomas[0]
		}
	}
	return Idiomas[0]
}
