package textos

import "testing"

func TestDetectar(t *testing.T) {
	casos := []struct {
		entorno []string
		quiere  string
	}{
		{nil, "en"},
		{[]string{"LANG=es_ES.UTF-8"}, "es"},
		{[]string{"LANG=en_GB.UTF-8"}, "en"},
		{[]string{"LANG=C"}, "en"},
		{[]string{"LANG=en_US.UTF-8", "LC_ALL=es_ES.UTF-8"}, "es"}, // LC_ALL manda
		{[]string{"LANG=es_ES.UTF-8", "LC_MESSAGES=en_US.UTF-8"}, "en"},
		{[]string{"TERM=xterm"}, "en"},
	}
	for _, c := range casos {
		if got := Detectar(c.entorno); got != c.quiere {
			t.Errorf("Detectar(%v) = %s, se esperaba %s", c.entorno, got, c.quiere)
		}
	}
}

func TestSiguienteYDe(t *testing.T) {
	if Idiomas[0] != "en" {
		t.Fatal("el inglés debe ser el idioma por defecto")
	}
	if Siguiente("en") != "es" || Siguiente("es") != "en" || Siguiente("xx") != "en" {
		t.Error("la rotación de idiomas no es en → es → en")
	}
	if De("xx").Nombre != "English" {
		t.Error("un idioma desconocido debe caer en inglés")
	}
}

func TestTodosLosIdiomasCompletos(t *testing.T) {
	for _, l := range Idiomas {
		tx := De(l)
		for i, s := range tx.Secciones {
			if s == "" || tx.Cortos[i] == "" {
				t.Errorf("%s: falta el nombre de la sección %d", l, i)
			}
		}
		for nombre, v := range map[string]string{"Habilidades": tx.Habilidades, "Formacion": tx.Formacion,
			"Gracias": tx.Gracias, "Pulsa": tx.Pulsa, "Despedida": tx.Despedida, "FinTiempo": tx.FinTiempo,
			"Salir": tx.Salir, "Idioma": tx.Idioma, "PlanoAviso": tx.PlanoAviso} {
			if v == "" {
				t.Errorf("%s: falta %s", l, nombre)
			}
		}
	}
}
