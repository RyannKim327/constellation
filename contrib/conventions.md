# Code conventions

## Packages

- `github.com/RyannKim327/constellation` holds the public API. Keep it free of
  imports from `elements` to avoid dependency cycles.
- `github.com/RyannKim327/constellation/elements` holds thin HTML tag helpers.
- `github.com/RyannKim327/constellation/middleware` holds response helpers.
- `github.com/RyannKim327/constellation/status` holds the built-in 404 and 403
  page handlers. Register them from your app with `SetErrorPages`.
- `api/` and `web/` hold this app's example endpoints. `docs/` holds the
  documentation routes and renderer. `pwa.go` holds the PWA wiring.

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

Asset endpoints such as the manifest and service worker use the `Api` handler
and set their own `Content-Type` and `Cache-Control` headers. Register them
before `StartServer`, as `pwa.go` does from `init`.

## PWA

Call `constellation.SetPWA` once with the manifest path, theme color, and
service-worker path. Keep the manifest, service worker, and icons under
`static/` so they are embedded with the rest of the assets. When the cached
shell changes, update the `CACHE` constant in `static/sw.js` so clients drop the
old cache. Use PNG icons at 192x192 and 512x512 for installability.

## Style and checks

Format with `gofmt`, then run:

```bash
go vet ./...
go build ./...
```

Follow existing naming and keep comments short. Update `docs/` for user-facing
changes and `contrib/` for internal changes.
