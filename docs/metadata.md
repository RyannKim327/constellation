# Metadata and favicon

Web pages get their `<title>`, `<meta>` tags, and icon link from the page
wrapper. Metadata is set per endpoint; the favicon is set once for the whole app.

## Page metadata

`Endpoint.Meta` is a slice of `middleware.Metadata` values. Each entry writes a
`<meta>` tag into the page `<head>`:

```go
type Metadata struct {
    Name    MetadataName
    Content string
    Charset string
}
```

| Field     | Rendered attribute       |
| --------- | ------------------------ |
| `Name`    | `name="..."`             |
| `Content` | `content="..."`          |
| `Charset` | `charset="..."`          |

Only non-empty fields are written. Four `MetadataName` constants cover the
common tags:

| Constant                     | Value         |
| ---------------------------- | ------------- |
| `middleware.AUTHOR`          | `author`      |
| `middleware.DESCRIPTION`     | `description` |
| `middleware.GENERATOR`       | `generator`   |
| `middleware.KEYWORDS`        | `keywords`    |

Use `middleware.MetadataName("theme-color")` for other names. Set the slice on a
web endpoint:

```go
import (
    "github.com/RyannKim327/constellation"
    "github.com/RyannKim327/constellation/middleware"
)

constellation.AddEndpoint(constellation.Endpoint{
    Path:  "/about",
    Title: "About",
    Meta: []middleware.Metadata{
        {Name: middleware.DESCRIPTION, Content: "About this app"},
        {Name: middleware.AUTHOR, Content: "Ryann Kim Sesgundo"},
        {Name: middleware.KEYWORDS, Content: "go, web, framework"},
        {Name: middleware.GENERATOR, Content: "Constellation"},
    },
    Handler: constellation.HandlerSetup{
        Web: func(r *constellation.Request) string {
            return "<h1>About</h1>"
        },
    },
})
```

The default `<meta charset="UTF-8">` and viewport tags are always present.
Metadata is only used for the endpoint that declares it: the built-in docs,
403, and 404 pages pass an empty slice, and API endpoints skip the HTML wrapper
entirely. `Name`, `Content`, `Charset`, and the page `Title` are escaped by the
page wrapper, so untrusted values are safe to pass in.

## Favicon

`StartServer` stores one icon for every rendered page, including the
documentation and error pages. It accepts SVG, PNG, JPEG, GIF, WebP, BMP, and
ICO bytes; the framework base64-encodes them into a data URL and writes the
detected media type. The icon is embedded in the binary, so there is no extra
file request at runtime. Values that are not recognised images are ignored.

```go
import (
    "embed"

    "github.com/RyannKim327/constellation"
)

//go:embed all:static
var StaticFS embed.FS

func main() {
    logo, err := StaticFS.ReadFile("static/logo.svg")
    if err != nil {
        panic(err)
    }

    constellation.StartServer(nil, logo)
}
```

Pass non-empty image bytes to `StartServer`. For example, an SVG produces
`<link rel="icon" type="image/svg+xml" href="data:image/svg+xml;base64,...">`,
while a PNG produces the same link with `image/png`. Without a call, the link is
emitted with an empty data URL.

## PWA manifest and service worker

Call `constellation.SetPWA` once to add the PWA tags to every rendered page:
a manifest link, a theme color, and a small service-worker registration script.

```go
constellation.SetPWA(constellation.PWASettings{
    Manifest:      "/manifest.webmanifest",
    ThemeColor:    "#0f172a",
    ServiceWorker: "/sw.js",
})
```

Each field is optional. `constellation init --pwa` generates a starter app with
this call, a manifest, PNG icons, and a service worker already wired up. The
generated worker caches only the manifest, icons, and `/static/` assets, never
API responses or page HTML. To clear its caches after logout, post
`{ type: "constellation:clear-cache" }` to the active worker.

## Direct page writing

Handlers normally go through `WebParser`, which forwards `Endpoint.Meta` to
`WebPage`. When writing a page yourself, pass the metadata slice explicitly:

```go
func WebParser(w http.ResponseWriter, meta []middleware.Metadata, title string, html string) (int, error)
func WebPage(w http.ResponseWriter, meta []middleware.Metadata, status int, title string, html string) (int, error)
```

Pass `nil` for no metadata. `WebPage` still adds the favicon link, stylesheet,
and default charset and viewport tags. See [Rendering](rendering.md) for the
rest of the document structure.
