# Constellation

<img src="static/logo.svg" alt="Constellation logo" width="96" height="96" />

Constellation is a small web framework for Go built with the standard library.
You register endpoints, return HTML from a handler, and the framework wraps the
result in a complete page. It has no third-party Go dependencies.

Developed by Ryann Kim Sesgundo with Opencode Big Pickle.

Current version: v1.1.0.

- Declarative routes with `constellation.Endpoint`
- HTML helpers in `lib/elements` for every common tag
- Server-rendered pages with Tailwind CSS utilities
- Per-page `<meta>` tags and an embedded favicon
- Markdown documentation embedded into the binary and served at `/docs`

## Requirements

- Go 1.27 or newer

## Quick start

```bash
go run .
```

Open <http://localhost:8000>.

## Hot reload

For development with hot reload, run the watcher instead of `go run .`:

```bash
go run ./lib/dev
```

It rebuilds and restarts the server whenever a `.go`, `.css`, or `.md` file
changes, then refreshes open browser tabs automatically. Set `PORT` to use a
different port. Build errors are reported in the terminal and leave the
previous server running.

## Navigation

### Web

| Path            | Description                              |
| --------------- | ---------------------------------------- |
| `/`             | Landing page and element examples.       |
| `/docs`         | Documentation index.                     |
| `/docs/<slug>`  | One page per Markdown file in `docs/`.    |

### User documentation

- [Getting started](docs/getting-started.md)
- [Routing](docs/routing.md)
- [API](docs/api.md)
- [Elements](docs/elements.md)
- [Rendering](docs/rendering.md)
- [Metadata and favicon](docs/metadata.md)
- [Styling](docs/styling.md)

### Contributing

- [Contribution guide](contrib/README.md)
- [Architecture](contrib/architecture.md)
- [Documentation workflow](contrib/documentation.md)
- [Code conventions](contrib/conventions.md)
- [Changelog](CHANGELOG.md)

## Project layout

```text
main.go                  entry point, embedded assets, example endpoints
go.mod
lib/interface.go         Endpoint, WebComponent, methods, permissions
lib/main.go              server startup and route registration
lib/middleware/http.go   HTML page wrapper and response headers
lib/elements/            HTML element helpers
lib/docs/                Markdown loading and /docs pages
lib/dev/                 development server with hot reload
src/api/                 example API endpoint
src/web/                 example web endpoint
static/styles.css        site stylesheet
static/logo.svg          embedded favicon source
docs/                    user guides (published at /docs)
contrib/                 contributor notes (repository only)
```

## Minimal example

```go
package main

import constellation "constellation/lib"

func main() {
    constellation.AddEndpoint(constellation.Endpoint{
        Path:       "/",
        Method:     constellation.GET,
        Permission: constellation.Unauthenticated,
        Title:      "Home",
        Handler: constellation.HandlerSetup{
            Web: func(r *constellation.Request) string {
                return "<h1>Hello, Constellation</h1>"
            },
        },
    })

    constellation.StartServer(nil)
}
```

`StartServer` registers each endpoint with `http.ServeMux` as an exact
`METHOD path` pattern and renders the handler's return value through
`middleware.WebParser`, which passes `Endpoint.Meta` to the page wrapper.

## Styling

`static/styles.css` is embedded with `embed.FS` and passed to `StartServer`.
The page wrapper loads the Tailwind CSS v4 browser build, so utility classes can
be set through a component's `Class` field and theme tokens can be defined with
`@theme`. See [the styling guide](docs/styling.md) for the full setup.

## Metadata and favicon

Set `Endpoint.Meta` to add `<meta>` tags to one page, and call
`middleware.SetFavicon` once at startup to add an embedded icon to every page:

```go
import (
    "embed"
    "encoding/base64"

    constellation "constellation/lib"
    "constellation/lib/middleware"
)

//go:embed all:static
var StaticFS embed.FS

func main() {
    logo, err := StaticFS.ReadFile("static/logo.svg")
    if err != nil {
        panic(err)
    }
    middleware.SetFavicon(base64.StdEncoding.EncodeToString(logo))

    constellation.AddEndpoint(constellation.Endpoint{
        Path:  "/",
        Title: "Home",
        Meta: []middleware.Metadata{
            {Name: middleware.DESCRIPTION, Content: "A small Go web framework"},
        },
        Handler: constellation.HandlerSetup{
            Web: func(r *constellation.Request) string {
                return "<h1>Hello</h1>"
            },
        },
    })

    constellation.StartServer(nil)
}
```

`SetFavicon` takes base64-encoded SVG data. See the
[metadata and favicon guide](docs/metadata.md) for all metadata names, direct
`WebPage` calls, and caveats.

## Development checks

```bash
gofmt -l .
go vet ./...
go build ./...
```

## License

Released under the [MIT License](LICENSE.md).
