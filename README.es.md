# alfonsoadiego-ssh

[English](README.md)

Mi currículum, interactivo, por SSH:

```sh
ssh alfonsoadiego.es
```

Quien se conecta entra directamente en una aplicación de terminal (sin shell
ni usuarios de sistema detrás), hecha en Go con
[Wish](https://github.com/charmbracelet/wish),
[Bubble Tea](https://github.com/charmbracelet/bubbletea),
[Lip Gloss](https://github.com/charmbracelet/lipgloss) y
[Harmonica](https://github.com/charmbracelet/harmonica).

- Intro con cielo de estrellas y el nombre apareciendo con un barrido.
- Secciones (Sobre mí, Experiencia, Proyectos, Contacto) con subrayado que se
  desliza con muelle y contenido que entra en cascada.
- Se adapta al tamaño de la terminal: rótulo grande, nombre compacto o
  pestañas cortas según el espacio.
- En inglés y en español (`i` para cambiar).
- Siete temas de color inspirados en Omarchy (Catppuccin por defecto); se
  rotan con `r`.
- Enlaces de contacto clicables (OSC 8) en las terminales que lo soportan.
- Sin PTY (`ssh -T`, o con un comando) devuelve el CV en texto plano.

## Contenido e idiomas

El CV está en dos ficheros: [`cv.en.yaml`](cv.en.yaml) (inglés, el de por
defecto) y [`cv.es.yaml`](cv.es.yaml) (español). Hay que mantener los dos con
las mismas entradas; un test lo comprueba. Las frases de la propia interfaz
están en `internal/textos`.

La app arranca en español si el cliente manda `LANG=es_…` (muchos clientes
SSH lo envían por defecto) y en inglés en cualquier otro caso. Con `i` se
cambia de idioma en cualquier momento.

El binario lleva copias embebidas; para cambiar el contenido sin
recompilar, arranca con `-cv-dir /ruta` (un directorio con los dos ficheros).

## Probar en local

```sh
go run . -local             # la app directamente en esta terminal, sin SSH
go run .                     # escucha en 127.0.0.1:23234
ssh -p 23234 localhost
ssh -T -p 23234 localhost    # versión en texto plano
```

La primera vez crea la clave de host en `.ssh/cvssh_ed25519` (ignorada por git).

## Tests

```sh
go test -race ./...
```

Incluyen tests de integración que levantan el servidor SSH en un puerto
libre y se conectan con un cliente SSH real (texto plano, app, despedida,
cierre por tiempo y límites).

## Opciones

Cada opción admite también variable de entorno.

| Opción | Entorno | Por defecto | Qué hace |
|---|---|---|---|
| `-host` | `CVSSH_HOST` | `127.0.0.1` | Dirección de escucha (`0.0.0.0` en producción) |
| `-puerto` | `CVSSH_PUERTO` | `23234` | Puerto SSH (`22` en producción) |
| `-cv-dir` | `CVSSH_CV_DIR` | (embebidos) | Directorio con `cv.en.yaml` y `cv.es.yaml` |
| `-clave` | `CVSSH_CLAVE` | `.ssh/cvssh_ed25519` | Clave de host; se crea si no existe |
| `-max-por-ip` | `CVSSH_MAX_POR_IP` | `3` | Sesiones simultáneas por IP |
| `-max-total` | `CVSSH_MAX_TOTAL` | `100` | Sesiones simultáneas en total |
| `-duracion` | `CVSSH_DURACION` | `15m` | Duración máxima de una sesión |
| `-local` | | `false` | Ejecuta la app en la terminal propia, sin servidor |
| `-inactividad` | `CVSSH_INACTIVIDAD` | `5m` | Cierre por inactividad |

Además, cada IP puede abrir una ráfaga de 6 sesiones nuevas y, después, una
cada 2 segundos.

## Pipeline y artefactos

La pipeline de GitLab pasa `gofmt`, `go vet` y los tests con detector de
carreras, manda la cobertura a SonarQube y compila binarios estáticos para
linux/amd64. En `master` y en los tags publica:

- **Binarios** en el Package Registry (paquete genérico `cvssh`):

  ```sh
  curl -fLo cvssh --header "PRIVATE-TOKEN: <token>" \
    "https://<gitlab>/api/v4/projects/apps%2Falfonsoadiego-ssh/packages/generic/cvssh/<versión>/cvssh-linux-amd64"
  sudo install -m 755 cvssh /usr/local/bin/cvssh
  ```

- Con el `Dockerfile` se puede construir una imagen en local; la CI ya no la
  publica (el CV no corre en Kubernetes):

  ```sh
  docker build -t cvssh . && docker run -d --name cvssh -p 22:2222 -v cvssh:/data cvssh
  ```

La versión es el tag (`v1.0.0`) o, en `master`, `0.1.<nº de pipeline>`.

## Producción

Corre en un VPS pico de netcup (stack `terraform/stacks/vps-netcup` del repo
`infra`): la app en el puerto 22 y el SSH de administración en el 2222. El job
`vps` de la CI le entrega cada binario nuevo. Hay una unidad de systemd de ejemplo
en [`deploy/cvssh.service`](deploy/cvssh.service): corre con un usuario sin
privilegios y la capacidad `CAP_NET_BIND_SERVICE` para poder abrir el 22.

```sh
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o cvssh .
```
