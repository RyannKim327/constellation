# Code conventions

## Packages

- `github.com/RyannKim327/constellation` holds the public API. Keep it free of
  imports from `elements` to avoid dependency cycles.
- `github.com/RyannKim327/constellation/elements` holds thin HTML tag helpers.
- `github.com/RyannKim327/constellation/middleware` holds response helpers.
- `github.com/RyannKim327/constellation/status` holds the built-in 404 and 403
  page handlers. Register them from your app with `SetErrorPages`.

## Elements

Name helper functions after the HTML tag they render. Keep the body to a single
`render("tag", element)` call. Add new void tags to `voidElements` in
`elements/render.go`.

Pass user input through `Text` or `Attributes`, never as a raw string in
`Children`. Raw strings are reserved for trusted HTML such as rendered
Markdown.

## Endpoints

Register endpoints in `main.go` before `StartServer`. Set `Title` so the page
has a useful title. Use `Public` for public endpoints (`AuthOnly` and `AdminOnly`
for protected ones); those checks are configured in
`middleware/access-controller.go`.

## Style and checks

Format with `gofmt`, then run:

```bash
go vet ./...
go build ./...
```

Follow existing naming and keep comments short. Update `docs/` for user-facing
changes and `contrib/` for internal changes.
