# Constellation

Constellation is a small web framework for Go built with the standard library.
You register endpoints, return HTML from a handler, and the framework wraps the
result in a complete page. The framework core has no third-party Go
dependencies; the `db` package and CLI use pure-Go drivers for SQLite,
PostgreSQL, and MySQL.

Developed by Ryann Kim Sesgundo with Opencode Big Pickle.

Current version: v1.5.0.

- Declarative routes with `constellation.Endpoint`
- HTML helpers in `elements` for every common tag
- Server-rendered pages with Tailwind CSS utilities
- Per-page `<meta>` tags and an embedded favicon
- Model-based database migrations from Go structs (`constellation migrate`)
- ORM-style queries (`db.Select`, `db.Insert`, `db.Update`, `db.Delete`)
- Markdown documentation embedded into the binary and served at `/docs`

## Requirements

- Go 1.27 or newer

## Quick start

`go get` only downloads the module; it cannot create files. Install the CLI,
then scaffold a starter app in the current directory (or pass a directory name):

```bash
go install github.com/RyannKim327/constellation/cmd/constellation@latest
constellation init
```

Add `--pwa` to generate a web app manifest, app icons, and a service worker:

```bash
constellation init --pwa
```

`go get github.com/RyannKim327/constellation` remains available when adding the
framework to an existing app. After that, import
`github.com/RyannKim327/constellation` and register your endpoints as shown in
the minimal example below.

## Hot reload

Install the command once and make sure `$(go env GOPATH)/bin` is on your `PATH`:

```bash
go install github.com/RyannKim327/constellation/cmd/constellation@latest
```

Then run the watcher from your app directory:

```bash
constellation dev
```

Without installing, the same command can be run from source:

```bash
go run github.com/RyannKim327/constellation/cmd/constellation dev
```

It rebuilds and restarts the server whenever a `.go`, `.css`, or `.md` file
changes, then refreshes open browser tabs automatically. Set `PORT` to use a
different port. Build errors are reported in the terminal and leave the
previous server running. Use `constellation -v` to print the version.

## Navigation

### Web

| Path           | Description                            |
| -------------- | -------------------------------------- |
| `/`            | Landing page and element examples.     |
| `/docs`        | Documentation index.                   |
| `/docs/<slug>` | One page per Markdown file in `docs/`. |

### User documentation

- [Getting started](docs/getting-started.md)
- [Routing](docs/routing.md)
- [API](docs/api.md)
- [Elements](docs/elements.md)
- [Rendering](docs/rendering.md)
- [Metadata and favicon](docs/metadata.md)
- [Static files](docs/static.md)
- [Styling](docs/styling.md)
- [Database migrations](docs/migrations.md)
- [Querying the database](docs/querying.md)

### Contributing

- [Contribution guide](contrib/README.md)
- [Architecture](contrib/architecture.md)
- [Documentation workflow](contrib/documentation.md)
- [Code conventions](contrib/conventions.md)
- [Changelog](CHANGELOG.md)

## Project layout

```text
constellation.go         server startup and route registration
database.go              SetDatabase and model registration
interface.go             Endpoint, WebComponent, methods, permissions
db/                      query API and pure-Go SQL drivers
schema/                  model tags and SQL generation
cmd/constellation/       CLI with `init`, `dev`, and `migrate` subcommands
dev/                     hot-reload implementation used by the CLI
middleware/              HTML page wrapper and response headers
elements/                HTML element helpers
docs/                    user guides (Markdown)
contrib/                 contributor notes (repository only)
go.mod
```

## Minimal example

```go
package main

import (
    "os"

    "github.com/RyannKim327/constellation"
    "github.com/RyannKim327/constellation/elements"
)

func main() {
    css, _ := os.ReadFile("static/styles.css")
    logo, _ := os.ReadFile("static/logo.svg")

    constellation.AddEndpoint(constellation.Endpoint{
        Path:  "/",
        Title: "Home",
        Handler: constellation.HandlerSetup{
            Web: func(r *constellation.Request) string {
                return elements.Main(constellation.WebComponent{
                    Children: []any{
                        elements.H1(constellation.WebComponent{Text: "Hello, Constellation"}),
                        // Files in ./static are served at /static/ automatically.
                        elements.Img(constellation.WebComponent{
                            Attributes: map[string]string{"src": "/static/img.png", "alt": "My image"},
                        }),
                    },
                })
            },
        },
    })

    constellation.StartServer(css, logo)
}
```

`StartServer` registers each endpoint with `http.ServeMux` as an exact
`METHOD path` pattern and renders the handler's return value through
`middleware.WebParser`, which passes `Endpoint.Meta` to the page wrapper.

## Static files and styling

Files in `./static` are served automatically at `/static/` (for example,
`static/img.png` is available as `/static/img.png`). Set a different directory
with `constellation.SetStaticDir("static")`, or pass `""` to disable it. See
[the static files guide](docs/static.md) for URL mapping, custom prefixes,
embedded assets, and caching.

`static/styles.css` can be read from disk and passed to `StartServer`; the page
wrapper loads the Tailwind CSS v4 browser build, so utility classes can be set
through a component's `Class` field and theme tokens can be defined with
`@theme`. See [the styling guide](docs/styling.md) for the full setup.

## Metadata and favicon

Set `Endpoint.Meta` to add `<meta>` tags to one page, and pass the SVG bytes to
`StartServer` to add an embedded icon to every page:

```go
import (
    "embed"

    "github.com/RyannKim327/constellation"
    "github.com/RyannKim327/constellation/middleware"
)

//go:embed all:static
var StaticFS embed.FS

func main() {
    logo, err := StaticFS.ReadFile("static/logo.svg")
    if err != nil {
        panic(err)
    }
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

    constellation.StartServer(nil, logo)
}
```

`StartServer` takes the raw SVG bytes as its second argument. See the
[metadata and favicon guide](docs/metadata.md) for all metadata names, direct
`WebPage` calls, and caveats.

## Database migrations

Define models as Go structs with `constellation` tags and set the database in
`main`:

```go
type User struct {
    ID    int64  `constellation:"pk,auto"`
    Name  string `constellation:"varchar(120),not null"`
    Email string `constellation:"varchar(255),unique,not null"`
}

func main() {
    constellation.SetDatabase("database.sqlite")
    // ... register endpoints ...
    constellation.StartServer(css, logo)
}
```

Then run `constellation migrate` from your project root. It reads `SetDatabase`
and the tagged structs from your Go source without starting the server, creates
or updates the tables, and records applied migrations in a `migrations` table.
SQLite, PostgreSQL (`postgres://`), and MySQL (`mysql://`) are supported,
including hosted providers such as Neon, Supabase, and Aiven. See the
[migrations guide](docs/migrations.md) for tag options, `--dry-run`, and `.sql`
migration files.

To query the same models from your handlers, import
`github.com/RyannKim327/constellation/db` and call `db.Open()`:

```go
conn, _ := db.Open()
user := User{Name: "Alice", Email: "alice@example.com"}
_ = db.Insert(conn, &user)

users, _ := db.Select[User](conn).Where("name = ?", "Alice").All()
_, _ = db.Update[User](conn).Set("name", "Alicia").Where("id = ?", user.ID).Exec()
_, _ = db.Delete[User](conn).Where("id = ?", user.ID).Exec()
```

See the [querying guide](docs/querying.md) for all builders and raw SQL helpers.

## Development checks

```bash
gofmt -l .
go vet ./...
go build ./...
```

## License

Released under the [MIT License](LICENSE.md).
