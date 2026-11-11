package main

import (
	"strings"
	"testing"

	"github.com/alfonsoadiego/alfonsoadiego-ssh/internal/cv"
)

// Los CV embebidos deben cargar, estar completos y tener la misma forma en
// los dos idiomas (mismo número de puestos, proyectos, etc.).
func TestCVEmbebidos(t *testing.T) {
	cvs, err := cv.CargarIdiomas("", cvEmbebidos)
	if err != nil {
		t.Fatal(err)
	}
	for idioma, c := range cvs {
		if len(c.Experiencia) == 0 || len(c.Formacion) == 0 || len(c.Contacto.Enlaces) == 0 {
			t.Errorf("%s: al CV le faltan secciones", idioma)
		}
		if strings.Contains(string(cvEmbebidos[idioma]), "PENDIENTE") {
			t.Errorf("%s: el CV tiene campos PENDIENTE", idioma)
		}
	}
	en, es := cvs["en"], cvs["es"]
	if len(en.Experiencia) != len(es.Experiencia) || len(en.Proyectos) != len(es.Proyectos) ||
		len(en.Formacion) != len(es.Formacion) || len(en.Contacto.Enlaces) != len(es.Contacto.Enlaces) ||
		len(en.SobreMi.Habilidades) != len(es.SobreMi.Habilidades) {
		t.Error("las versiones en inglés y en español no tienen las mismas entradas")
	}
	for i := range en.Experiencia {
		if en.Experiencia[i].Empresa != es.Experiencia[i].Empresa {
			t.Errorf("puesto %d: empresas distintas (%q / %q)", i, en.Experiencia[i].Empresa, es.Experiencia[i].Empresa)
		}
	}
}
