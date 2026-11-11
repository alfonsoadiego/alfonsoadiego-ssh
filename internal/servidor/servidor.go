// Paquete servidor monta el servidor SSH (Wish) que sirve el currículum.
//
// No hay sshd ni shell: Wish habla el protocolo SSH y, en vez de abrir una
// shell, hace pasar cada sesión por una cadena de middlewares que termina en
// la app de Bubble Tea.
package servidor

import (
	"net"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/ssh"
	"github.com/charmbracelet/wish"
	bm "github.com/charmbracelet/wish/bubbletea"
	"github.com/charmbracelet/wish/logging"
	"github.com/charmbracelet/wish/ratelimiter"
	"github.com/muesli/termenv"
	"golang.org/x/time/rate"

	"github.com/alfonsoadiego/alfonsoadiego-ssh/internal/cv"
	"github.com/alfonsoadiego/alfonsoadiego-ssh/internal/limite"
	"github.com/alfonsoadiego/alfonsoadiego-ssh/internal/textos"
	"github.com/alfonsoadiego/alfonsoadiego-ssh/internal/tui"
)

// Config reúne todo lo configurable del servidor.
type Config struct {
	Host, Puerto string
	ClaveHost    string        // ruta de la clave de host; se crea si no existe
	MaxPorIP     int           // sesiones simultáneas por IP
	MaxTotal     int           // sesiones simultáneas en total
	Duracion     time.Duration // duración máxima de una sesión
	Inactividad  time.Duration // cierre por inactividad
	// Conexiones nuevas por IP: Rafaga seguidas y después una cada Intervalo.
	Rafaga    int
	Intervalo time.Duration
}

const (
	// AnchoTextoPlano es el ancho del CV cuando el cliente no pide terminal.
	AnchoTextoPlano = 78
)

// claveEstado es la clave con la que se guarda el *tui.Estado en el
// contexto de la sesión, para compartirlo entre middlewares.
type claveEstado struct{}

// Nuevo crea el servidor; falta llamar a ListenAndServe.
func Nuevo(cfg Config, cvs map[string]*cv.CV) (*ssh.Server, error) {
	limitador := limite.Nuevo(cfg.MaxPorIP, cfg.MaxTotal)
	frecuencia := ratelimiter.NewRateLimiter(rate.Every(cfg.Intervalo), cfg.Rafaga, 10_000)

	return wish.NewServer(
		wish.WithAddress(net.JoinHostPort(cfg.Host, cfg.Puerto)),
		wish.WithHostKeyPath(cfg.ClaveHost),
		// Topes duros por si la app no cerrase a tiempo por sí misma.
		wish.WithMaxTimeout(cfg.Duracion+time.Minute),
		wish.WithIdleTimeout(cfg.Inactividad+time.Minute),
		// Ojo: el último middleware de la lista es el PRIMERO que se ejecuta.
		// Orden real: frecuencia → límite de sesiones → log → texto plano /
		// despedida → app.
		wish.WithMiddleware(
			bm.MiddlewareWithColorProfile(manejadorApp(cvs, cfg), termenv.ANSI256),
			textoPlanoYDespedida(cvs),
			logging.Middleware(),
			limitador.Middleware(),
			ratelimiter.Middleware(frecuencia),
		),
	)
}

// manejadorApp crea una app de Bubble Tea por sesión, con los colores
// adaptados a la terminal del cliente y en su idioma (según su LANG).
func manejadorApp(cvs map[string]*cv.CV, cfg Config) bm.Handler {
	return func(s ssh.Session) (tea.Model, []tea.ProgramOption) {
		pty, _, _ := s.Pty()
		est, _ := s.Context().Value(claveEstado{}).(*tui.Estado)
		if est == nil {
			est = &tui.Estado{}
		}
		est.R = rendererSesion(s)
		m := tui.Nuevo(cvs, textos.Detectar(s.Environ()), est.R, pty.Window.Width, pty.Window.Height, cfg.Duracion, cfg.Inactividad, est)
		return m, []tea.ProgramOption{tea.WithAltScreen()}
	}
}

// rendererSesion crea el renderer de colores de la sesión a partir de las
// variables TERM y COLORTERM del cliente. No usamos bm.MakeRenderer porque
// pregunta a la terminal por su color de fondo y espera la respuesta: una
// terminal que no contesta deja al visitante varios segundos en negro. El
// fondo lo pone el tema, así que no necesitamos saberlo.
func rendererSesion(s ssh.Session) *lipgloss.Renderer {
	pty, _, _ := s.Pty()
	env := entornoSSH(append(s.Environ(), "TERM="+pty.Term))
	r := lipgloss.NewRenderer(s, termenv.WithEnvironment(env), termenv.WithUnsafe(), termenv.WithColorCache(true))
	if r.ColorProfile() > termenv.ANSI256 { // menos colores que 256: forzamos 256
		r.SetColorProfile(termenv.ANSI256)
	}
	r.SetHasDarkBackground(true)
	return r
}

// entornoSSH expone el entorno que manda el cliente a termenv.
type entornoSSH []string

func (e entornoSSH) Environ() []string { return e }

func (e entornoSSH) Getenv(k string) string {
	for _, v := range e {
		if strings.HasPrefix(v, k+"=") {
			return v[len(k)+1:]
		}
	}
	return ""
}

// textoPlanoYDespedida: sin PTY (ssh -T, o con un comando) escribe el CV en
// texto plano y cierra. Con PTY deja pasar a la app y, cuando esta termina,
// se despide.
func textoPlanoYDespedida(cvs map[string]*cv.CV) wish.Middleware {
	return func(next ssh.Handler) ssh.Handler {
		return func(s ssh.Session) {
			if _, _, ok := s.Pty(); !ok {
				idioma := textos.Detectar(s.Environ())
				wish.Print(s, cvs[idioma].TextoPlano(AnchoTextoPlano, textos.De(idioma)))
				return
			}
			est := &tui.Estado{}
			s.Context().SetValue(claveEstado{}, est)
			next(s)
			if est.R == nil {
				return
			}
			tx := textos.De(est.Idioma)
			msg := tx.Despedida
			if est.PorTiempo {
				msg = tx.FinTiempo
			}
			// Se reutiliza el renderer de la app: crear otro volvería a
			// preguntar a la terminal por su fondo y se quedaría esperando.
			// Lip Gloss normaliza los saltos a \n; en un PTY hacen falta \r\n.
			// Antes, devolver a la terminal su color de fondo original.
			color := lipgloss.Color(est.Tema.Secundario)
			wish.Print(s, tui.RestaurarFondo+"\r\n  "+est.R.NewStyle().Foreground(color).Render(msg)+"\r\n\r\n")
		}
	}
}
