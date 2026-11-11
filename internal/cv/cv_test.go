package cv

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/alfonsoadiego/alfonsoadiego-ssh/internal/textos"
)

const yamlMinimo = `
nombre: Ana Prueba
titular: Ingeniera
lema: Un lema
sobre_mi:
  parrafos: ["Primer párrafo bastante largo para que haya que partirlo en varias líneas cuando el ancho es pequeño."]
  habilidades: [Go, Java]
experiencia:
  - puesto: Arquitecta
    empresa: ACME
    periodo: 2020 – hoy
    descripcion: Diseño de sistemas.
    logros: [Logro uno]
    tecnologias: [Go]
formacion:
  - {titulo: Ingeniería, centro: Universidad, periodo: 2005 – 2010}
proyectos_intro: Mis proyectos.
proyectos:
  - nombre: Proyecto X
    descripcion: Algo útil.
    enlace: https://ejemplo.es
contacto:
  intro: Escríbeme.
  enlaces:
    - {etiqueta: Correo, valor: ana@ejemplo.es, url: "mailto:ana@ejemplo.es"}
`

func TestCargarDesdeEmbebido(t *testing.T) {
	c, err := Cargar("", []byte(yamlMinimo))
	if err != nil {
		t.Fatal(err)
	}
	if c.Nombre != "Ana Prueba" || len(c.Experiencia) != 1 || c.Experiencia[0].Empresa != "ACME" {
		t.Fatalf("CV mal leído: %+v", c)
	}
	if got := c.Contacto.Enlaces[0].URL; got != "mailto:ana@ejemplo.es" {
		t.Errorf("url = %q", got)
	}
}

func TestCargarDesdeFicheroTienePrioridad(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "cv.yaml")
	if err := os.WriteFile(ruta, []byte("nombre: Desde Fichero\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	c, err := Cargar(ruta, []byte(yamlMinimo))
	if err != nil {
		t.Fatal(err)
	}
	if c.Nombre != "Desde Fichero" {
		t.Errorf("nombre = %q, se esperaba el del fichero", c.Nombre)
	}
}

func TestCargarErrores(t *testing.T) {
	casos := map[string]struct {
		ruta  string
		datos string
	}{
		"fichero inexistente": {ruta: "/no/existe.yaml"},
		"YAML roto":           {datos: "nombre: [sin cerrar"},
		"sin nombre":          {datos: "titular: Algo\n"},
	}
	for nombre, c := range casos {
		t.Run(nombre, func(t *testing.T) {
			if _, err := Cargar(c.ruta, []byte(c.datos)); err == nil {
				t.Error("se esperaba un error")
			}
		})
	}
}

func TestTextoPlano(t *testing.T) {
	c, _ := Cargar("", []byte(yamlMinimo))
	const ancho = 40
	txt := c.TextoPlano(ancho, textos.De("es"))

	for _, debe := range []string{"Ana Prueba", "SOBRE MÍ", "EXPERIENCIA", "Arquitecta — ACME (2020 – hoy)",
		"PROYECTOS", "Mis proyectos.", "→ https://ejemplo.es", "CONTACTO", "ana@ejemplo.es", "Habilidades: Go, Java", "FORMACIÓN", "Ingeniería — Universidad (2005 – 2010)"} {
		if !strings.Contains(txt, debe) {
			t.Errorf("falta %q en el texto plano", debe)
		}
	}
	if strings.Contains(txt, "\x1b[") {
		t.Error("el texto plano no debe llevar códigos de color")
	}
	for _, l := range strings.Split(txt, "\n") {
		// La última línea de aviso es fija; el resto respeta el ancho.
		if l == textos.De("es").PlanoAviso {
			continue
		}
		if n := utf8.RuneCountInString(l); n > ancho {
			t.Errorf("línea de %d > %d: %q", n, ancho, l)
		}
	}
}

func TestTextoPlanoEnIngles(t *testing.T) {
	c, _ := Cargar("", []byte(yamlMinimo))
	txt := c.TextoPlano(78, textos.De("en"))
	for _, debe := range []string{"ABOUT", "EXPERIENCE", "EDUCATION", "PROJECTS", "CONTACT", "Skills: Go, Java"} {
		if !strings.Contains(txt, debe) {
			t.Errorf("falta %q en el texto plano en inglés", debe)
		}
	}
}

func TestCargarIdiomas(t *testing.T) {
	embebidos := map[string][]byte{"en": []byte("nombre: In English\n"), "es": []byte("nombre: En español\n")}
	cvs, err := CargarIdiomas("", embebidos)
	if err != nil {
		t.Fatal(err)
	}
	if cvs["en"].Nombre != "In English" || cvs["es"].Nombre != "En español" {
		t.Errorf("CV por idioma mal cargados: %q / %q", cvs["en"].Nombre, cvs["es"].Nombre)
	}

	dir := t.TempDir()
	for l, n := range map[string]string{"en": "From dir", "es": "Desde dir"} {
		if err := os.WriteFile(filepath.Join(dir, "cv."+l+".yaml"), []byte("nombre: "+n+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	cvs, err = CargarIdiomas(dir, embebidos)
	if err != nil || cvs["es"].Nombre != "Desde dir" {
		t.Errorf("con directorio debería leer de ahí: %v %+v", err, cvs)
	}

	if _, err := CargarIdiomas(t.TempDir(), embebidos); err == nil {
		t.Error("un directorio sin los ficheros debería dar error")
	}
}

func TestExportarJSON(t *testing.T) {
	c, _ := Cargar("", []byte(yamlMinimo))
	dir := filepath.Join(t.TempDir(), "salida")
	if err := ExportarJSON(map[string]*CV{"en": c}, dir); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "cv.en.json"))
	if err != nil {
		t.Fatal(err)
	}
	var crudo map[string]any
	if err := json.Unmarshal(b, &crudo); err != nil {
		t.Fatal(err)
	}
	// Los nombres de campo son los del YAML.
	for _, k := range []string{"nombre", "sobre_mi", "experiencia", "formacion", "proyectos", "contacto"} {
		if _, ok := crudo[k]; !ok {
			t.Errorf("falta el campo %q en el JSON", k)
		}
	}
	var vuelta CV
	if err := json.Unmarshal(b, &vuelta); err != nil || vuelta.Experiencia[0].Empresa != "ACME" {
		t.Errorf("el JSON no reproduce el CV: %v", err)
	}
}
