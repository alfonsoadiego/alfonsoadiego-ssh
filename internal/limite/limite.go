// Paquete limite acota las sesiones simultáneas por IP y en total.
package limite

import (
	"net"
	"sync"

	"github.com/charmbracelet/ssh"
	"github.com/charmbracelet/wish"
)

// MsgLimite va en los dos idiomas: se rechaza antes de saber el del cliente.
const MsgLimite = "Too many sessions from your address; close one or come back later. / " +
	"Demasiadas sesiones desde tu dirección; cierra alguna o vuelve en un rato."

type Limitador struct {
	mu       sync.Mutex
	porIP    map[string]int
	total    int
	maxPorIP int
	maxTotal int
}

func Nuevo(maxPorIP, maxTotal int) *Limitador {
	return &Limitador{porIP: map[string]int{}, maxPorIP: maxPorIP, maxTotal: maxTotal}
}

func (l *Limitador) entrar(ip string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.total >= l.maxTotal || l.porIP[ip] >= l.maxPorIP {
		return false
	}
	l.porIP[ip]++
	l.total++
	return true
}

func (l *Limitador) salir(ip string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.total--
	if l.porIP[ip]--; l.porIP[ip] <= 0 {
		delete(l.porIP, ip)
	}
}

// IP devuelve la IP (sin puerto) del cliente de la sesión.
func IP(s ssh.Session) string {
	host, _, err := net.SplitHostPort(s.RemoteAddr().String())
	if err != nil {
		return s.RemoteAddr().String()
	}
	return host
}

// Middleware rechaza la sesión si se supera el límite.
func (l *Limitador) Middleware() wish.Middleware {
	return func(next ssh.Handler) ssh.Handler {
		return func(s ssh.Session) {
			ip := IP(s)
			if !l.entrar(ip) {
				wish.Fatalln(s, MsgLimite)
				return
			}
			defer l.salir(ip)
			next(s)
		}
	}
}
