# alfonsoadiego-ssh

[Español](README.es.md)

My résumé, interactive, over SSH:

```sh
ssh alfonsoadiego.es
```

You land straight in a terminal application, with no shell and no system users
behind it. It is written in Go with [Wish](https://github.com/charmbracelet/wish),
[Bubble Tea](https://github.com/charmbracelet/bubbletea),
[Lip Gloss](https://github.com/charmbracelet/lipgloss) and
[Harmonica](https://github.com/charmbracelet/harmonica).

- Adapts to the terminal size, from a large banner to short tabs.
- English and Spanish (`i` to switch; the initial language comes from `LANG`).
- Seven colour themes (`r` to rotate) and clickable links where the terminal supports them.
- Without a PTY (`ssh -T`, or with a command) it returns the résumé as plain text.
- Limits per IP, in total, by duration and by inactivity.

## Run it locally

```sh
go run . -local             # the app in this terminal, no SSH
go run .                     # listens on 127.0.0.1:23234
ssh -p 23234 localhost
ssh -T -p 23234 localhost    # plain text
```

The first run creates the host key in `.ssh/cvssh_ed25519`, which git ignores.

## Content

The résumé lives in [`cv.en.yaml`](cv.en.yaml) and [`cv.es.yaml`](cv.es.yaml). A
test checks that both have the same entries. The binary embeds them; use
`-cv-dir /path` to change the content without rebuilding.

## Tests

```sh
go test -race ./...
```

They include integration tests that start the SSH server on a free port and
connect to it with a real SSH client.

## Options

| Flag | Environment | Default | What it does |
|---|---|---|---|
| `-host` | `CVSSH_HOST` | `127.0.0.1` | Listen address |
| `-puerto` | `CVSSH_PUERTO` | `23234` | SSH port |
| `-cv-dir` | `CVSSH_CV_DIR` | (embedded) | Directory with both résumé files |
| `-clave` | `CVSSH_CLAVE` | `.ssh/cvssh_ed25519` | Host key, created if missing |
| `-max-por-ip` | `CVSSH_MAX_POR_IP` | `3` | Concurrent sessions per IP |
| `-max-total` | `CVSSH_MAX_TOTAL` | `100` | Concurrent sessions in total |
| `-duracion` | `CVSSH_DURACION` | `15m` | Maximum session length |
| `-inactividad` | `CVSSH_INACTIVIDAD` | `5m` | Idle timeout |
| `-local` | | `false` | Run in your own terminal, without a server |

## Production

It runs on a small VPS as an unprivileged user with `CAP_NET_BIND_SERVICE`, so it
can listen on port 22; see [`deploy/cvssh.service`](deploy/cvssh.service). CI
builds a static binary and delivers it on every push to `master`.

This repository is a mirror of my self-hosted GitLab.
