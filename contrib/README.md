# Contributing

These notes are for people working on Constellation itself. Guides for people
using the framework live in [docs/](../docs/) and are published at `/docs`.

## Setup

You need Go 1.27 or newer. The project uses only the standard library.

The root package is a library, so run `go run .` from an app that imports it.
For hot reload, install the CLI from this repository:

```bash
go install ./cmd/constellation
```

Then run `constellation dev` from the app directory. The site is served at
`http://localhost:8000` unless `PORT` is set.

## Layout

| Path                  | Responsibility                                      |
| --------------------- | --------------------------------------------------- |
| `constellation.go`    | Server startup and route registration.              |
| `interface.go`        | Public types, methods, permissions, endpoint registry. |
| `cmd/constellation/`  | CLI with the `dev` subcommand.                      |
| `dev/`                | Hot-reload implementation used by the CLI.          |
| `middleware/`         | HTML page wrapper and response headers.             |
| `elements/`           | One helper per HTML tag.                            |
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
