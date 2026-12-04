# Architecture

Constellation is a thin layer over Go's `net/http`. This repository is the
example app: it imports the framework packages, declares routes, and adds a
progressive web app on top. The framework core never imports the element
helpers, the docs pages, or this app; those packages import the core instead.

## Boot sequence

```text
pwa.go init()
  └── registerPWA(pwaAssets)      SetPWA and register /manifest, /sw.js, icons

main()
  ├── docs.Register(DocsFS)       register /docs and /docs/<slug>
  ├── AddEndpoint(...)            register application endpoints
  ├── StaticFS.ReadFile(css)      read embedded stylesheet
  ├── StaticFS.ReadFile(logo)     read embedded SVG icon
  └── StartServer(css, logo)
        ├── SetFavicon(logo)      store the data URL source for page icons
        ├── SetStylesheet(css)    store CSS for the page wrapper
        ├── ServeMux.HandleFunc   one exact "METHOD path" pattern per endpoint
        └── ListenAndServe        listen on :8000
```

## Endpoint registry

The framework's `interface.go` defines `Endpoint` and a package-level
`Endpoints` slice. `AddEndpoint` normalizes empty paths to `/`, empty methods to
`GET`, and empty permissions to `Unauthenticated` before appending. Permission
values are enforced by `middleware.AccessController` before the endpoint handler
runs.

This app registers endpoints from three places: `web.Index`, `api.SampleApi`,
and the documentation endpoints created by `docs.Register`. `pwa.go` registers
its asset endpoints from an `init` function so they exist before `main` runs.

## Request flow

The framework matches the request with `http.ServeMux`, runs
`middleware.AccessController`, calls the endpoint's handler with the request cast
to `*Request`, and passes the returned HTML string and `Endpoint.Meta` to
`middleware.WebParser`. The wrapper writes the full HTML document, the response
headers, the title, `<meta>` tags, the embedded CSS, the favicon data URL, and
any PWA tags configured with `SetPWA`. 404 and 403 responses call
`middleware.WebPage` with an empty metadata slice.

## Element rendering

`elements/render.go` in the framework contains the shared renderer:

- `Class` and `Attributes` are written as HTML attributes, sorted by name.
- `Text` and attribute values are escaped with `html.EscapeString`.
- Strings in `Children` are inserted as raw HTML.
- Void tags are rendered without a closing tag.

Each helper in the other files is a thin `render("tag", element)` call.

## Documentation pages

`main.go` embeds `docs/` with `go:embed docs` and passes the `embed.FS` to
`docs.Register`. `docs/web.go` reads each Markdown file once at startup,
derives its title and summary, and registers a normal endpoint for it.
`docs/markdown.go` converts the trusted Markdown to HTML with a small
standard-library renderer. Nothing is read from disk while serving requests.

## PWA assets

`pwa.go` embeds `static/manifest.webmanifest`, `static/sw.js`, and the PNG
icons, calls `constellation.SetPWA`, and registers a GET endpoint for each
asset. The manifest must be served from the app origin for the browser to offer
installation, so the files are served by the same server instead of a CDN.

The service worker caches the app shell on install, deletes stale caches on
activate, and uses network-first fetching with a cached fallback while offline.
Bump the `CACHE` name in `static/sw.js` whenever the cached shell changes.
