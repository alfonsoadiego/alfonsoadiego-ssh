// alfonsoadiego-ssh sirve un currículum interactivo por SSH.
//
// Quien se conecta entra directamente en la aplicación (Bubble Tea sobre
// Wish): no hay shell ni usuarios de sistema detrás. Con -local, la misma
// app se ejecuta en la terminal propia, sin servidor.
//
// Mapa del código:
//
//	main.go                  opciones y arranque
//	cv.en.yaml, cv.es.yaml   el contenido del CV en inglés y en español
//	internal/textos          frases de la interfaz en cada idioma
//	internal/cv              carga del YAML y versión en texto plano
//	internal/servidor        servidor SSH y cadena de middlewares
//	internal/limite          sesiones simultáneas por IP y en total
//	internal/tui             la app: estado, animaciones y pintado
package main

import (
	"context"
	_ "embed"
	"errors"
	"flag"
	"fmt"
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

	"github.com/alfonsoadiego/alfonsoadiego-ssh/internal/cv"
	"github.com/alfonsoadiego/alfonsoadiego-ssh/internal/servidor"
	"github.com/alfonsoadiego/alfonsoadiego-ssh/internal/textos"
	"github.com/alfonsoadiego/alfonsoadiego-ssh/internal/tui"
)

// Copias embebidas del CV en cada idioma.
var (
	//go:embed cv.en.yaml
	cvEn []byte
	//go:embed cv.es.yaml
	cvEs []byte

	cvEmbebidos = map[string][]byte{"en": cvEn, "es": cvEs}
)

func main() {
	var cfg servidor.Config
	flag.StringVar(&cfg.Host, "host", entorno("CVSSH_HOST", "127.0.0.1"), "dirección en la que escuchar (0.0.0.0 en producción)")
	flag.StringVar(&cfg.Puerto, "puerto", entorno("CVSSH_PUERTO", "23234"), "puerto SSH")
	flag.StringVar(&cfg.ClaveHost, "clave", entorno("CVSSH_CLAVE", ".ssh/cvssh_ed25519"), "clave de host (se crea si no existe)")
	flag.IntVar(&cfg.MaxPorIP, "max-por-ip", entornoInt("CVSSH_MAX_POR_IP", 3), "sesiones simultáneas por IP")
	flag.IntVar(&cfg.MaxTotal, "max-total", entornoInt("CVSSH_MAX_TOTAL", 100), "sesiones simultáneas en total")
	flag.DurationVar(&cfg.Duracion, "duracion", entornoDur("CVSSH_DURACION", 15*time.Minute), "duración máxima de una sesión")
	flag.DurationVar(&cfg.Inactividad, "inactividad", entornoDur("CVSSH_INACTIVIDAD", 5*time.Minute), "cierre por inactividad")
	dirCV := flag.String("cv-dir", entorno("CVSSH_CV_DIR", ""), "directorio con cv.en.yaml y cv.es.yaml (vacío: copias embebidas)")
	local := flag.Bool("local", false, "ejecutar la app en esta terminal, sin servidor SSH")
	exportar := flag.String("exportar-json", "", "escribir cv.en.json y cv.es.json en este directorio y salir (los usa la web)")
	flag.Parse()
	cfg.Rafaga, cfg.Intervalo = 6, 2*time.Second

	cvs, err := cv.CargarIdiomas(*dirCV, cvEmbebidos)
	if err != nil {
		log.Fatal("No se pudo cargar el CV", "error", err)
	}

	if *exportar != "" {
		if err := cv.ExportarJSON(cvs, *exportar); err != nil {
			log.Fatal("No se pudo exportar el CV", "error", err)
		}
		return
	}
	if *local {
		ejecutarLocal(cvs, cfg)
		return
	}
	servir(cvs, cfg)
}

// ejecutarLocal lanza la app sobre la terminal propia en vez de un canal SSH.
// El tamaño real de la ventana llega enseguida en un WindowSizeMsg.
// El idioma inicial sale de LANG, como haría un cliente SSH.
func ejecutarLocal(cvs map[string]*cv.CV, cfg servidor.Config) {
	r := lipgloss.DefaultRenderer()
	m := tui.Nuevo(cvs, textos.Detectar(os.Environ()), r, 80, 24, cfg.Duracion, cfg.Inactividad, &tui.Estado{R: r})
	_, err := tea.NewProgram(m, tea.WithAltScreen()).Run()
	fmt.Print(tui.RestaurarFondo)
	if err != nil {
		log.Fatal("La app ha fallado", "error", err)
	}
}

// servir arranca el servidor SSH y lo para limpiamente con Ctrl+C o SIGTERM.
func servir(cvs map[string]*cv.CV, cfg servidor.Config) {
	srv, err := servidor.Nuevo(cfg, cvs)
	if err != nil {
		log.Fatal("No se pudo crear el servidor", "error", err)
	}

	hecho := make(chan os.Signal, 1)
	signal.Notify(hecho, os.Interrupt, syscall.SIGTERM)
	log.Info("Sirviendo el CV por SSH", "dirección", net.JoinHostPort(cfg.Host, cfg.Puerto))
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
