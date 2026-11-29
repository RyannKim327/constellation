# Contributing

These notes are for people working on Constellation itself. Guides for people
using the framework live in [docs/](../docs/) and are published at `/docs`.

## Setup

You need Go 1.27 or newer. The project uses only the standard library.

```bash
go run .
```

The site is served at `http://localhost:8000`. For hot reload during
development, run `go run ./dev` instead.

## Layout

| Path                  | Responsibility                                      |
| --------------------- | --------------------------------------------------- |
| `main.go`             | Server startup and route registration.              |
| `interface.go`        | Public types, methods, permissions, endpoint registry. |
| `middleware/`         | HTML page wrapper and response headers.             |
| `elements/`           | One helper per HTML tag.                            |
| `dev/`                | Development server with hot reload.                 |
| `docs/`               | User guides (Markdown).                             |
| `contrib/`            | Contributor notes.                                  |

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
