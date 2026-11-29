# Contributing

These notes are for people working on Constellation itself. Guides for people
using the framework live in [docs/](../docs/) and are published at `/docs`.

## Setup

You need Go 1.27 or newer. The project uses only the standard library. The
`replace` in `go.mod` points at the sibling `../constellation` checkout so this
app builds against the current framework source.

```bash
go run .
```

The site is served at `http://localhost:8000`. For hot reload, run the CLI from
this directory:

```bash
go run github.com/RyannKim327/constellation/cmd/constellation dev
```

Install the CLI with `go install github.com/RyannKim327/constellation/cmd/constellation@latest`
to use `constellation dev` directly.

## Layout

| Path                  | Responsibility                                      |
| --------------------- | --------------------------------------------------- |
| `main.go`             | Embeds assets, registers endpoints, starts server.  |
| `api/`, `web/`        | Example API and web endpoints.                      |
| `docs/`               | User guides (Markdown source for `/docs`).          |
| `static/styles.css`   | Site stylesheet, embedded at build time.            |
| `static/logo.svg`     | Favicon source, embedded and base64-encoded at boot. |
| `contrib/`            | Contributor notes (not published on the site).      |

## Before submitting

```bash
gofmt -w .
go vet ./...
go build ./...
```

Keep changes small and focused. Update the relevant Markdown in `docs/` or
`contrib/` when behavior changes.

## Further reading

- [Architecture](architecture.md)
- [Documentation workflow](documentation.md)
- [Code conventions](conventions.md)
