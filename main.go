// alfonsoadiego-ssh sirve un currículum interactivo por SSH.
//
// Quien se conecta entra directamente en la aplicación (Bubble Tea sobre
// Wish): no hay shell ni usuarios de sistema detrás.
package main

import (
	"context"
	_ "embed"
	"errors"
	"flag"
	"net"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/log"
	"github.com/charmbracelet/ssh"
	"github.com/charmbracelet/wish"
	bm "github.com/charmbracelet/wish/bubbletea"
	"github.com/charmbracelet/wish/logging"
	"github.com/charmbracelet/wish/ratelimiter"
	"github.com/muesli/termenv"
	"golang.org/x/time/rate"

	"github.com/alfonsoadiego/alfonsoadiego-ssh/internal/cv"
	"github.com/alfonsoadiego/alfonsoadiego-ssh/internal/limite"
	"github.com/alfonsoadiego/alfonsoadiego-ssh/internal/tui"
)

//go:embed cv.yaml
var cvEmbebido []byte

type claveEstado struct{}

var lipglossRosa = lipgloss.Color("#F472B6")

func entorno(clave, defecto string) string {
	if v := os.Getenv(clave); v != "" {
		return v
	}
	return defecto
}

func entornoInt(clave string, defecto int) int {
	if v, err := strconv.Atoi(os.Getenv(clave)); err == nil {
		return v
	}
	return defecto
}

func entornoDur(clave string, defecto time.Duration) time.Duration {
	if v, err := time.ParseDuration(os.Getenv(clave)); err == nil {
		return v
	}
	return defecto
}

func main() {
	host := flag.String("host", entorno("CVSSH_HOST", "127.0.0.1"), "dirección en la que escuchar (0.0.0.0 en producción)")
	puerto := flag.String("puerto", entorno("CVSSH_PUERTO", "23234"), "puerto SSH")
	rutaCV := flag.String("cv", entorno("CVSSH_CV", ""), "fichero YAML del CV (vacío: copia embebida)")
	clave := flag.String("clave", entorno("CVSSH_CLAVE", ".ssh/cvssh_ed25519"), "clave de host (se crea si no existe)")
	maxIP := flag.Int("max-por-ip", entornoInt("CVSSH_MAX_POR_IP", 3), "sesiones simultáneas por IP")
	maxTotal := flag.Int("max-total", entornoInt("CVSSH_MAX_TOTAL", 100), "sesiones simultáneas en total")
	duracion := flag.Duration("duracion", entornoDur("CVSSH_DURACION", 15*time.Minute), "duración máxima de una sesión")
	inactividad := flag.Duration("inactividad", entornoDur("CVSSH_INACTIVIDAD", 5*time.Minute), "cierre por inactividad")
	local := flag.Bool("local", false, "ejecutar la app en esta terminal, sin servidor SSH")
	flag.Parse()

	curriculum, err := cv.Cargar(*rutaCV, cvEmbebido)
	if err != nil {
		log.Fatal("No se pudo cargar el CV", "error", err)
	}

	if *local {
		// La misma app, pero sobre la terminal propia en vez de un canal SSH.
		// El tamaño real llega enseguida en un WindowSizeMsg.
		r := lipgloss.DefaultRenderer()
		m := tui.Nuevo(curriculum, r, 80, 24, *duracion, *inactividad, &tui.Estado{R: r})
		if _, err := tea.NewProgram(m, tea.WithAltScreen()).Run(); err != nil {
			log.Fatal("La app ha fallado", "error", err)
		}
		return
	}

	limitador := limite.Nuevo(*maxIP, *maxTotal)
	// Nuevas sesiones por IP: ráfaga de 6 y luego una cada 2 s.
	frecuencia := ratelimiter.NewRateLimiter(rate.Every(2*time.Second), 6, 10_000)

	app := func(s ssh.Session) (tea.Model, []tea.ProgramOption) {
		pty, _, _ := s.Pty()
		est, _ := s.Context().Value(claveEstado{}).(*tui.Estado)
		if est == nil {
			est = &tui.Estado{}
		}
		est.R = bm.MakeRenderer(s)
		m := tui.Nuevo(curriculum, est.R, pty.Window.Width, pty.Window.Height, *duracion, *inactividad, est)
		return m, []tea.ProgramOption{tea.WithAltScreen()}
	}

	// Sin PTY (ssh -T, o con un comando): CV en texto plano. Con PTY: la app,
	// y al salir una despedida.
	plano := func(next ssh.Handler) ssh.Handler {
		return func(s ssh.Session) {
			if _, _, ok := s.Pty(); !ok {
				wish.Print(s, curriculum.TextoPlano(78))
				return
			}
			est := &tui.Estado{}
			s.Context().SetValue(claveEstado{}, est)
			next(s)
			if est.R == nil {
				return
			}
			msg := "✦ Gracias por pasarte. ¡Hasta pronto!"
			if est.PorTiempo {
				msg = "⏱ Se ha acabado el tiempo de la sesión. Vuelve cuando quieras."
			}
			// Lip Gloss normaliza los saltos a \n; en un PTY hacen falta \r\n.
			wish.Print(s, "\r\n  "+est.R.NewStyle().Foreground(lipglossRosa).Render(msg)+"\r\n\r\n")
		}
	}

	srv, err := wish.NewServer(
		wish.WithAddress(net.JoinHostPort(*host, *puerto)),
		wish.WithHostKeyPath(*clave),
		wish.WithMaxTimeout(*duracion+time.Minute),
		wish.WithIdleTimeout(*inactividad+time.Minute),
		// El último middleware de la lista es el primero que se ejecuta.
		wish.WithMiddleware(
			bm.MiddlewareWithColorProfile(app, termenv.ANSI256),
			plano,
			logging.Middleware(),
			limitador.Middleware(),
			ratelimiter.Middleware(frecuencia),
		),
	)
	if err != nil {
		log.Fatal("No se pudo crear el servidor", "error", err)
	}

	hecho := make(chan os.Signal, 1)
	signal.Notify(hecho, os.Interrupt, syscall.SIGTERM)
	log.Info("Sirviendo el CV por SSH", "dirección", net.JoinHostPort(*host, *puerto))
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, ssh.ErrServerClosed) {
			log.Error("El servidor se ha parado", "error", err)
			hecho <- nil
		}
	}()

	<-hecho
	log.Info("Parando…")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil && !errors.Is(err, ssh.ErrServerClosed) {
		log.Error("Error al parar", "error", err)
	}
}
