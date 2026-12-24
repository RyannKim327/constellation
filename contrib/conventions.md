# Code conventions

## Packages

- `github.com/RyannKim327/constellation` holds the public API. Keep it free of
  imports from `elements` to avoid dependency cycles.
- `github.com/RyannKim327/constellation/elements` holds thin HTML tag helpers.
- `github.com/RyannKim327/constellation/middleware` holds response helpers.
- `github.com/RyannKim327/constellation/status` holds the built-in 404 and 403
  page handlers. Register them from your app with `SetErrorPages`.
- `github.com/RyannKim327/constellation/schema` holds model tag parsing and
  dialect-specific SQL generation. Keep it free of database drivers so both the
  root package and the CLI can import it.
- `github.com/RyannKim327/constellation/db` holds the query API and is the only
  package that imports third-party SQL drivers; `cmd/constellation` shares its
  DSN resolution.

## Elements

Name helper functions after the HTML tag they render. Keep the body to a single
`render("tag", element)` call. Add new void tags to `voidElements` in
`elements/render.go`.

Pass user input through `Text` or `Attributes`, never as a raw string in
`Children`. Raw strings are reserved for trusted HTML such as rendered
Markdown.

## Endpoints

Register endpoints in `main.go` before `StartServer`. Set `Title` so the page
has a useful title. Use `Unauthenticated` for public endpoints; private endpoints
need checks configured in `middleware/access-controller.go`.

## Models

Name struct fields after SQL columns in Go-style PascalCase; the schema package
converts them to snake_case. Declare constraints and SQL types with
`constellation:"..."` tags. Never interpolate unvalidated strings into
generated SQL; identifiers and default values are quoted or validated in
`schema/`, and query values are always passed as placeholders through
`database/sql`.

## Style and checks

Format with `gofmt`, then run:

```bash
go vet ./...
go build ./...
```

Follow existing naming and keep comments short. Update `docs/` for user-facing
changes and `contrib/` for internal changes.
