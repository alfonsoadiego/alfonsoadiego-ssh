package main

import (
	"strings"
	"testing"

	"github.com/alfonsoadiego/alfonsoadiego-ssh/internal/cv"
)

// El cv.yaml embebido debe cargar y estar completo.
func TestCVEmbebido(t *testing.T) {
	c, err := cv.Cargar("", cvEmbebido)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Experiencia) == 0 || len(c.Formacion) == 0 || len(c.Contacto.Enlaces) == 0 {
		t.Error("al CV le faltan secciones")
	}
	if strings.Contains(string(cvEmbebido), "PENDIENTE") {
		t.Error("el CV tiene campos PENDIENTE")
	}
}
