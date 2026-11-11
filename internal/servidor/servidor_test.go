package servidor

// Tests de integración: levantan el servidor SSH en un puerto libre y se
// conectan con un cliente SSH de verdad (golang.org/x/crypto/ssh).

import (
	"bytes"
	"errors"
	"io"
	"net"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	charmssh "github.com/charmbracelet/ssh"
	gossh "golang.org/x/crypto/ssh"

	"github.com/alfonsoadiego/alfonsoadiego-ssh/internal/cv"
	"github.com/alfonsoadiego/alfonsoadiego-ssh/internal/limite"
	"github.com/alfonsoadiego/alfonsoadiego-ssh/internal/textos"
)

func cvsPrueba() map[string]*cv.CV {
	return map[string]*cv.CV{
		"en": {Nombre: "Alfonso Adiego", Titular: "Software Architect",
			SobreMi: cv.SobreMi{Parrafos: []string{"Hello from the tests."}}},
		"es": {Nombre: "Alfonso Adiego", Titular: "Arquitecto de software",
			SobreMi: cv.SobreMi{Parrafos: []string{"Hola desde las pruebas."}}},
	}
}

// arrancar levanta el servidor y devuelve su dirección.
func arrancar(t *testing.T, cfg Config) string {
	t.Helper()
	cfg.Host, cfg.Puerto = "127.0.0.1", "0"
	cfg.ClaveHost = filepath.Join(t.TempDir(), "clave")
	if cfg.MaxPorIP == 0 {
		cfg.MaxPorIP = 3
	}
	if cfg.MaxTotal == 0 {
		cfg.MaxTotal = 100
	}
	if cfg.Duracion == 0 {
		cfg.Duracion = time.Minute
	}
	if cfg.Inactividad == 0 {
		cfg.Inactividad = time.Minute
	}
	if cfg.Rafaga == 0 {
		cfg.Rafaga, cfg.Intervalo = 100, time.Millisecond
	}
	srv, err := Nuevo(cfg, cvsPrueba())
	if err != nil {
		t.Fatal(err)
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		if err := srv.Serve(l); err != nil && !errors.Is(err, charmssh.ErrServerClosed) {
			t.Logf("servidor: %v", err)
		}
	}()
	t.Cleanup(func() { _ = srv.Close() })
	return l.Addr().String()
}

// conectar abre una conexión SSH sin credenciales, como haría un visitante.
func conectar(t *testing.T, dir string) *gossh.Client {
	t.Helper()
	c, err := gossh.Dial("tcp", dir, &gossh.ClientConfig{
		User:            "visitante",
		HostKeyCallback: gossh.InsecureIgnoreHostKey(),
		Timeout:         5 * time.Second,
	})
	if err != nil {
		t.Fatalf("no se pudo conectar: %v", err)
	}
	t.Cleanup(func() { _ = c.Close() })
	return c
}

// salidaSegura acumula la salida de una sesión de forma concurrente.
type salidaSegura struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *salidaSegura) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *salidaSegura) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

// esperar comprueba cond cada poco hasta un plazo.
func esperar(t *testing.T, plazo time.Duration, cond func() bool) bool {
	t.Helper()
	fin := time.Now().Add(plazo)
	for time.Now().Before(fin) {
		if cond() {
			return true
		}
		time.Sleep(20 * time.Millisecond)
	}
	return false
}

// abrirApp abre una sesión con PTY (la app interactiva) y devuelve su salida.
func abrirApp(t *testing.T, c *gossh.Client) (*gossh.Session, *salidaSegura) {
	s, out, _ := abrirAppConEntrada(t, c)
	return s, out
}

// abrirAppConEntrada es como abrirApp, pero devuelve también la entrada
// para poder «pulsar» teclas.
func abrirAppConEntrada(t *testing.T, c *gossh.Client) (*gossh.Session, *salidaSegura, io.Writer) {
	t.Helper()
	s, err := c.NewSession()
	if err != nil {
		t.Fatal(err)
	}
	out := &salidaSegura{}
	s.Stdout, s.Stderr = out, out
	entrada, err := s.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := s.RequestPty("xterm-256color", 30, 100, gossh.TerminalModes{}); err != nil {
		t.Fatal(err)
	}
	if err := s.Shell(); err != nil {
		t.Fatal(err)
	}
	return s, out, entrada
}

func TestSinPTYDevuelveTextoPlano(t *testing.T) {
	dir := arrancar(t, Config{})
	casos := []struct {
		lang, debe, seccion string
	}{
		{"", "Hello from the tests.", "ABOUT"},                 // sin LANG: inglés
		{"es_ES.UTF-8", "Hola desde las pruebas.", "SOBRE MÍ"}, // LANG español
		{"en_GB.UTF-8", "Hello from the tests.", "ABOUT"},
	}
	for _, c := range casos {
		t.Run("LANG="+c.lang, func(t *testing.T) {
			s, err := conectar(t, dir).NewSession()
			if err != nil {
				t.Fatal(err)
			}
			if c.lang != "" {
				if err := s.Setenv("LANG", c.lang); err != nil {
					t.Fatal(err)
				}
			}
			out, err := s.Output("")
			if err != nil {
				t.Fatalf("la sesión sin PTY debería acabar bien: %v", err)
			}
			txt := string(out)
			if !strings.Contains(txt, "Alfonso Adiego") || !strings.Contains(txt, c.debe) || !strings.Contains(txt, c.seccion) {
				t.Errorf("no llega el CV en el idioma esperado:\n%s", txt)
			}
			if strings.Contains(txt, "\x1b[") {
				t.Error("el texto plano no debe llevar códigos de color")
			}
		})
	}
}

func TestConPTYArrancaLaApp(t *testing.T) {
	dir := arrancar(t, Config{})
	s, out := abrirApp(t, conectar(t, dir))
	defer s.Close()
	if !esperar(t, 5*time.Second, func() bool { return strings.Contains(out.String(), "\x1b[?1049h") }) {
		t.Fatal("la app debería entrar en la pantalla alternativa")
	}
	if !esperar(t, 5*time.Second, func() bool { return strings.Contains(out.String(), "\x1b]11;") }) {
		t.Error("la app debería pedir el fondo del tema (OSC 11)")
	}
}

func TestDespedidaAlSalir(t *testing.T) {
	dir := arrancar(t, Config{})
	s, out, entrada := abrirAppConEntrada(t, conectar(t, dir))
	esperar(t, 5*time.Second, func() bool { return strings.Contains(out.String(), "\x1b[?1049h") })
	_, _ = entrada.Write([]byte("q"))
	if err := s.Wait(); err != nil {
		t.Fatalf("la sesión debería cerrarse limpia: %v", err)
	}
	txt := out.String()
	if !strings.Contains(txt, textos.De("en").Despedida) {
		t.Error("falta la despedida")
	}
	if !strings.Contains(txt, "\x1b]111") {
		t.Error("al salir hay que devolver el fondo original (OSC 111)")
	}
}

func TestCierrePorDuracion(t *testing.T) {
	dir := arrancar(t, Config{Duracion: 500 * time.Millisecond})
	s, out := abrirApp(t, conectar(t, dir))
	done := make(chan error, 1)
	go func() { done <- s.Wait() }()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("la sesión no se cerró al acabar el tiempo")
	}
	if !strings.Contains(out.String(), textos.De("en").FinTiempo) {
		t.Error("falta el aviso de fin de tiempo")
	}
}

func TestLimitePorIP(t *testing.T) {
	dir := arrancar(t, Config{MaxPorIP: 2})
	c := conectar(t, dir)
	for i := 0; i < 2; i++ {
		s, out := abrirApp(t, c)
		defer s.Close()
		if !esperar(t, 5*time.Second, func() bool { return strings.Contains(out.String(), "\x1b[?1049h") }) {
			t.Fatalf("la sesión %d debería entrar", i+1)
		}
	}
	s, out := abrirApp(t, c)
	err := s.Wait()
	var salida *gossh.ExitError
	if !errors.As(err, &salida) || salida.ExitStatus() == 0 {
		t.Errorf("la tercera sesión debería rechazarse con error; err = %v", err)
	}
	if !strings.Contains(out.String(), limite.MsgLimite) {
		t.Errorf("falta el aviso de límite; salida: %q", out.String())
	}
}

func TestLimiteDeFrecuencia(t *testing.T) {
	dir := arrancar(t, Config{Rafaga: 2, Intervalo: time.Hour})
	c := conectar(t, dir)
	rechazada := false
	for i := 0; i < 4; i++ {
		s, err := c.NewSession()
		if err != nil {
			rechazada = true
			break
		}
		if _, err := s.Output(""); err != nil {
			rechazada = true
			break
		}
	}
	if !rechazada {
		t.Error("tras la ráfaga, las sesiones nuevas deberían rechazarse")
	}
}
