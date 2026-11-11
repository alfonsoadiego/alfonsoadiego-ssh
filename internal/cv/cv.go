// Paquete cv carga el contenido del currículum desde YAML y lo sabe
// presentar en texto plano (para sesiones SSH sin terminal).
package cv

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"gopkg.in/yaml.v3"

	"github.com/alfonsoadiego/alfonsoadiego-ssh/internal/textos"
)

type CV struct {
	Nombre      string     `yaml:"nombre" json:"nombre"`
	Titular     string     `yaml:"titular" json:"titular"`
	Lema        string     `yaml:"lema" json:"lema"`
	Web         string     `yaml:"web" json:"web"`
	SobreMi     SobreMi    `yaml:"sobre_mi" json:"sobre_mi"`
	Experiencia []Puesto   `yaml:"experiencia" json:"experiencia"`
	Formacion   []Estudio  `yaml:"formacion" json:"formacion"`
	Proyectos   []Proyecto `yaml:"proyectos" json:"proyectos"`
	// ProyectosIntro es la entradilla que va antes de la lista de proyectos.
	ProyectosIntro string   `yaml:"proyectos_intro" json:"proyectos_intro"`
	Contacto       Contacto `yaml:"contacto" json:"contacto"`
}

type SobreMi struct {
	Parrafos    []string `yaml:"parrafos" json:"parrafos"`
	Habilidades []string `yaml:"habilidades" json:"habilidades"`
}

type Puesto struct {
	Puesto      string   `yaml:"puesto" json:"puesto"`
	Empresa     string   `yaml:"empresa" json:"empresa"`
	Periodo     string   `yaml:"periodo" json:"periodo"`
	Descripcion string   `yaml:"descripcion" json:"descripcion"`
	Logros      []string `yaml:"logros" json:"logros"`
	Tecnologias []string `yaml:"tecnologias" json:"tecnologias"`
}

type Estudio struct {
	Titulo  string `yaml:"titulo" json:"titulo"`
	Centro  string `yaml:"centro" json:"centro"`
	Periodo string `yaml:"periodo" json:"periodo"`
}

type Proyecto struct {
	Nombre      string   `yaml:"nombre" json:"nombre"`
	Descripcion string   `yaml:"descripcion" json:"descripcion"`
	Tecnologias []string `yaml:"tecnologias" json:"tecnologias"`
	Enlace      string   `yaml:"enlace" json:"enlace"`
}

type Contacto struct {
	Intro   string   `yaml:"intro" json:"intro"`
	Enlaces []Enlace `yaml:"enlaces" json:"enlaces"`
}

type Enlace struct {
	Etiqueta string `yaml:"etiqueta" json:"etiqueta"`
	Valor    string `yaml:"valor" json:"valor"`
	URL      string `yaml:"url" json:"url"`
}

// Cargar lee el CV de ruta si no está vacía; si no, usa la copia embebida.
func Cargar(ruta string, embebido []byte) (*CV, error) {
	datos := embebido
	if ruta != "" {
		b, err := os.ReadFile(ruta)
		if err != nil {
			return nil, fmt.Errorf("leyendo %s: %w", ruta, err)
		}
		datos = b
	}
	var c CV
	if err := yaml.Unmarshal(datos, &c); err != nil {
		return nil, fmt.Errorf("YAML del CV no válido: %w", err)
	}
	if c.Nombre == "" {
		return nil, fmt.Errorf("el CV no tiene «nombre»")
	}
	return &c, nil
}

// CargarIdiomas carga un CV por idioma (cv.<idioma>.yaml). Si dir no está
// vacío los lee de ese directorio; si no, usa las copias embebidas.
func CargarIdiomas(dir string, embebidos map[string][]byte) (map[string]*CV, error) {
	cvs := map[string]*CV{}
	for _, l := range textos.Idiomas {
		ruta := ""
		if dir != "" {
			ruta = filepath.Join(dir, "cv."+l+".yaml")
		}
		c, err := Cargar(ruta, embebidos[l])
		if err != nil {
			return nil, fmt.Errorf("CV en %s: %w", l, err)
		}
		cvs[l] = c
	}
	return cvs, nil
}

// ExportarJSON escribe cv.<idioma>.json en dir para cada CV. Es lo que
// consume la web: el mismo contenido que el SSH, con los mismos nombres de
// campo que el YAML.
func ExportarJSON(cvs map[string]*CV, dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for idioma, c := range cvs {
		b, err := json.MarshalIndent(c, "", "  ")
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, "cv."+idioma+".json"), append(b, '\n'), 0o644); err != nil {
			return err
		}
	}
	return nil
}

// TextoPlano devuelve el CV como texto sin colores, ajustado a ancho columnas,
// con los títulos en el idioma de tx.
func (c *CV) TextoPlano(ancho int, tx textos.Textos) string {
	envolver := func(s string, sangria int) string {
		cuerpo := lipgloss.NewStyle().Width(ancho - sangria).Render(strings.TrimSpace(s))
		pre := strings.Repeat(" ", sangria)
		lineas := strings.Split(cuerpo, "\n")
		for i := range lineas {
			lineas[i] = strings.TrimRight(pre+lineas[i], " ")
		}
		return strings.Join(lineas, "\n")
	}
	titulo := func(s string) string {
		return "\n" + strings.ToUpper(s) + "\n" + strings.Repeat("─", len([]rune(s))) + "\n"
	}

	var b strings.Builder
	b.WriteString(c.Nombre + "\n")
	b.WriteString(c.Titular + "\n")
	if c.Lema != "" {
		b.WriteString("\n" + envolver(c.Lema, 0) + "\n")
	}

	b.WriteString(titulo(tx.Secciones[0]))
	for _, p := range c.SobreMi.Parrafos {
		b.WriteString(envolver(p, 0) + "\n\n")
	}
	if len(c.SobreMi.Habilidades) > 0 {
		b.WriteString(envolver(tx.PlanoHabilidades+": "+strings.Join(c.SobreMi.Habilidades, ", "), 0) + "\n")
	}

	b.WriteString(titulo(tx.Secciones[1]))
	for _, p := range c.Experiencia {
		b.WriteString(fmt.Sprintf("* %s — %s (%s)\n", p.Puesto, p.Empresa, p.Periodo))
		if p.Descripcion != "" {
			b.WriteString(envolver(p.Descripcion, 2) + "\n")
		}
		for _, l := range p.Logros {
			b.WriteString(envolver("- "+l, 2) + "\n")
		}
		if len(p.Tecnologias) > 0 {
			b.WriteString(envolver("["+strings.Join(p.Tecnologias, ", ")+"]", 2) + "\n")
		}
		b.WriteString("\n")
	}

	if len(c.Formacion) > 0 {
		b.WriteString(titulo(tx.Formacion))
		for _, f := range c.Formacion {
			b.WriteString(envolver(fmt.Sprintf("* %s — %s (%s)", f.Titulo, f.Centro, f.Periodo), 0) + "\n")
		}
	}

	b.WriteString(titulo(tx.Secciones[2]))
	if c.ProyectosIntro != "" {
		b.WriteString(envolver(c.ProyectosIntro, 0) + "\n\n")
	}
	for _, p := range c.Proyectos {
		b.WriteString("* " + p.Nombre + "\n")
		b.WriteString(envolver(p.Descripcion, 2) + "\n")
		if p.Enlace != "" {
			b.WriteString("  → " + p.Enlace + "\n")
		}
		b.WriteString("\n")
	}

	b.WriteString(titulo(tx.Secciones[3]))
	if c.Contacto.Intro != "" {
		b.WriteString(envolver(c.Contacto.Intro, 0) + "\n\n")
	}
	for _, e := range c.Contacto.Enlaces {
		b.WriteString(fmt.Sprintf("  %-10s %s\n", e.Etiqueta, e.Valor))
	}
	b.WriteString("\n" + tx.PlanoAviso + "\n")
	return b.String()
}
