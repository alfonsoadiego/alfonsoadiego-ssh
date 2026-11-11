package limite

import (
	"sync"
	"testing"
)

func TestLimitePorIP(t *testing.T) {
	l := Nuevo(2, 100)
	if !l.entrar("1.1.1.1") || !l.entrar("1.1.1.1") {
		t.Fatal("las dos primeras sesiones deberían entrar")
	}
	if l.entrar("1.1.1.1") {
		t.Error("la tercera sesión de la misma IP no debería entrar")
	}
	if !l.entrar("2.2.2.2") {
		t.Error("otra IP sí debería entrar")
	}
	l.salir("1.1.1.1")
	if !l.entrar("1.1.1.1") {
		t.Error("al salir una, debería quedar hueco")
	}
}

func TestLimiteTotal(t *testing.T) {
	l := Nuevo(10, 2)
	l.entrar("a")
	l.entrar("b")
	if l.entrar("c") {
		t.Error("se ha superado el total")
	}
}

func TestSalirLimpiaElMapa(t *testing.T) {
	l := Nuevo(5, 5)
	l.entrar("a")
	l.salir("a")
	if len(l.porIP) != 0 || l.total != 0 {
		t.Errorf("quedan restos: porIP=%v total=%d", l.porIP, l.total)
	}
}

func TestConcurrencia(t *testing.T) {
	l := Nuevo(1000, 1000)
	var wg sync.WaitGroup
	for i := 0; i < 200; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if l.entrar("x") {
				l.salir("x")
			}
		}()
	}
	wg.Wait()
	if l.total != 0 {
		t.Errorf("total = %d tras entrar y salir todas", l.total)
	}
}
