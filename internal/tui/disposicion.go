package tui

import (
	"fmt"
	"math/rand"

	"github.com/charmbracelet/lipgloss"
)

// Este fichero calcula medidas y posiciones: qué cabe en la terminal,
// dónde va cada pestaña y cómo se reparten las estrellas.

const (
	anchoMaxContenido = 92 // la columna de texto no pasa de aquí aunque sobre sitio
	anchoMinDesliz    = 60 // por debajo no hay animación de deslizado
	anchoPestanasLarg = 60 // por debajo, nombres cortos en las pestañas
	altoMinRotulo     = 24 // filas mínimas para el rótulo grande

	// Cabecera: línea en blanco, rótulo (3), titular, blanco, pestañas,
	// subrayado y blanco. Sin rótulo, el nombre ocupa una línea y sobra un blanco.
	altCabRotulo  = 9
	altCabCompact = 6
	altPie        = 2  // línea en blanco y ayuda
	densidadCielo = 28 // una estrella por cada tantas celdas
)

// usaRotulo dice si cabe el nombre en letras grandes.
func (m *Modelo) usaRotulo() bool {
	r := rotulo(m.cv.Nombre)
	return r != nil && m.ancho >= len([]rune(r[0]))+6 && m.alto >= altoMinRotulo
}

// redimensionar recalcula la disposición y vuelve a pintar el contenido de
// las secciones para el nuevo ancho. Se llama al crear el modelo y con cada
// WindowSizeMsg.
func (m *Modelo) redimensionar(ancho, alto int) {
	m.ancho, m.alto = max(ancho, 20), max(alto, 8)
	m.anchoCont = min(m.ancho-4, anchoMaxContenido)
	m.margen = (m.ancho - m.anchoCont) / 2
	if m.usaRotulo() {
		m.altCab = altCabRotulo
	} else {
		m.altCab = altCabCompact
	}
	m.vp.Width = m.ancho
	m.vp.Height = max(m.alto-m.altCab-altPie, 3)
	interior := m.anchoCont
	if interior >= anchoMinDesliz {
		interior -= int(2 * desplaz)
	}
	m.anchoInterior = interior
	m.contenido = make([]string, len(nombresSecciones))
	for i := range nombresSecciones {
		m.contenido[i] = renderSeccion(i, m.cv, m.e, interior)
	}
	m.sembrarEstrellas()
	x, w := m.posTab(m.sec)
	m.tabX, m.tabW = x, w
	m.volcarContenido()
}

// sembrarEstrellas reparte el cielo de la intro; la semilla fija hace que
// el cielo sea siempre el mismo.
func (m *Modelo) sembrarEstrellas() {
	rng := rand.New(rand.NewSource(42))
	n := m.ancho * m.alto / densidadCielo
	m.estrellas = make([]estrella, n)
	for i := range m.estrellas {
		m.estrellas[i] = estrella{rng.Intn(m.ancho), rng.Intn(m.alto), rng.Float64() * 6.28, 0.6 + rng.Float64()*2}
	}
}

// etiquetas de pestaña según el ancho disponible.
func (m *Modelo) etiquetas() []string {
	nombres := nombresSecciones
	if m.ancho < anchoPestanasLarg {
		nombres = nombresCortos
	}
	out := make([]string, len(nombres))
	for i, n := range nombres {
		out[i] = fmt.Sprintf("%d %s", i+1, n)
	}
	return out
}

const sepTabs = "   "

// anchoTabs es el ancho total de la fila de pestañas.
func (m *Modelo) anchoTabs() int {
	w := 0
	for i, t := range m.etiquetas() {
		if i > 0 {
			w += len(sepTabs)
		}
		w += lipgloss.Width(t)
	}
	return w
}

// posTab devuelve la x (relativa al inicio de las pestañas) y ancho de la pestaña i.
func (m *Modelo) posTab(i int) (float64, float64) {
	x := 0
	for j, t := range m.etiquetas() {
		w := lipgloss.Width(t)
		if j == i {
			return float64(x), float64(w)
		}
		x += w + len(sepTabs)
	}
	return 0, 0
}
