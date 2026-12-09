# Contributing

These notes are for people working on the Constellation example app. Guides for
people using the framework live in [docs/](../docs/) and are published at
`/docs`.

## Setup

You need Go 1.27 or newer. The app imports the framework as a normal module
dependency (`github.com/RyannKim327/constellation v1.3.1`), so no sibling
checkout is required.

```bash
go mod download
go run .
```

The site is served at `http://localhost:8000`. For hot reload, run the CLI from
this directory:

```bash
go run github.com/RyannKim327/constellation/cmd/constellation dev
```

Install the CLI with `go install github.com/RyannKim327/constellation/cmd/constellation@latest`
to use `constellation dev` directly. Use `constellation init --pwa` to scaffold a
new app with the same PWA wiring this repository uses.

## Layout

| Path                          | Responsibility                                      |
| ----------------------------- | --------------------------------------------------- |
| `main.go`                     | Embeds assets, registers endpoints, starts server.  |
| `pwa.go`                      | Registers the manifest, service worker, and icons.  |
| `api/`, `web/`                | Example API and web endpoints.                      |
| `docs/`                       | User guides (Markdown source for `/docs`).          |
| `docs/web.go`                 | Registers one endpoint per Markdown file.           |
| `static/styles.css`           | Site stylesheet, embedded at build time.            |
| `static/logo.svg`             | Favicon source, embedded and base64-encoded at boot. |
| `static/manifest.webmanifest` | Web app manifest served at `/manifest.webmanifest`. |
| `static/sw.js`                | Service worker served at `/sw.js`.                  |
| `static/icon-192.png`         | Install icon (192x192).                             |
| `static/icon-512.png`         | Install icon (512x512).                             |
| `contrib/`                    | Contributor notes (not published on the site).      |

The framework serves `./static` at `/static/` automatically. This app also embeds
the same files so the binary stays self-contained.

## Before submitting

```bash
gofmt -w .
go vet ./...
go build ./...
```

Keep changes small and focused. Update the relevant Markdown in `docs/` or
`contrib/` when behavior changes. If you change files cached by the service
worker, update the `CACHE` constant in `static/sw.js`.

## Further reading

- [Architecture](architecture.md)
- [Documentation workflow](documentation.md)
- [Code conventions](conventions.md)
