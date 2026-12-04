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
entirely. Values are
inserted into the document as-is, so escape untrusted strings with
`html.EscapeString` before placing them in `Name`, `Content`, or `Charset`.

## Favicon

`StartServer` stores one icon for every rendered page, including the
documentation and error pages. It expects the raw SVG bytes; the framework
base64-encodes them into a data URL. The icon is embedded in the binary, so there
is no extra file request at runtime:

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

Pass non-empty SVG bytes to `StartServer`. The
generated tag is
`<link rel="icon" type="image/*" href="data:image/svg+xml;base64,...">`, so the
data should be an SVG file. Without a call, the link is emitted with an empty
data URL.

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
this call, a manifest, PNG icons, and a service worker already wired up.

Serve the manifest and service worker as normal GET endpoints. The sample app in
this repository keeps them under `static/`, embeds them with `embed.FS`, and
returns the right content types:

```go
//go:embed static/manifest.webmanifest static/sw.js
var pwaAssets embed.FS

func init() {
    constellation.SetPWA(constellation.PWASettings{
        Manifest:      "/manifest.webmanifest",
        ThemeColor:    "#0b0b0f",
        ServiceWorker: "/sw.js",
    })
}
```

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
