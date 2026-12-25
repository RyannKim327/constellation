# Getting Started

Constellation is a small web framework built with Go's standard library. You declare
endpoints, return HTML from a handler, and the framework wraps it in a page.

It requires Go 1.27 or newer and has no third-party dependencies.

Developed by Ryann Kim Sesgundo with Opencode Big Pickle.

## Create a project

Install the CLI and scaffold a starter app:

```bash
go install github.com/RyannKim327/constellation/cmd/constellation@latest
constellation init
```

This writes `main.go`, `static/styles.css`, `static/logo.svg`, and `.gitignore`
(plus `go.mod` when one is missing). Use `constellation init --pwa` to also add
`static/manifest.webmanifest`, app icons, a service worker, and a `pwa.go` file
that serves them. Existing files are skipped; pass `--force` to overwrite them.
Use `--no-deps` to skip the automatic `go get` and `go mod tidy` step.

## Project layout

```text
constellation.go         server startup
interface.go             Endpoint, WebComponent, and constants
cmd/constellation/       CLI with `init`, `dev`, and `migrate` subcommands
database.go              SetDatabase and model registration
db/                      query API and SQL drivers
schema/                  model tags and SQL generation
middleware/http.go       HTML page wrapper
elements/                HTML element helpers
dev/                     hot-reload implementation used by the CLI
docs/                    Markdown documentation
```

## A minimal app

```go
package main

import (
    "github.com/RyannKim327/constellation"
    "github.com/RyannKim327/constellation/elements"
)

func main() {
    constellation.AddEndpoint(constellation.Endpoint{
        Path:       "/",
        Method:     constellation.GET,
        Permission: constellation.Unauthenticated,
        Title:      "Home",
        Handler: constellation.HandlerSetup{
            Web: func(r *constellation.Request) string {
                return elements.Main(constellation.WebComponent{
                    Class: "page-shell",
                    Children: []any{
                        elements.H1(constellation.WebComponent{
                            Text: "Hello, Constellation",
                        }),
                        elements.P(constellation.WebComponent{
                            Text: "Built with Go.",
                        }),
                    },
                })
            },
        },
    })

    constellation.StartServer(nil, nil)
}
```

The `elements` helpers return HTML strings, so a `Web` handler can return one
directly. See [Elements](elements.md) for the available helpers.

Run it with `go run .` and open `http://localhost:8000`. For development with
automatic rebuilds and browser refresh, install the CLI once:

```bash
go install github.com/RyannKim327/constellation/cmd/constellation@latest
```

Then run the watcher from your app directory:

```bash
constellation dev
```

It watches `.go`, `.css`, and `.md` files and serves the app on the same port.
Set `PORT` to use a different port. The CLI can also be run from source with
`go run github.com/RyannKim327/constellation/cmd/constellation dev`.

## Static files

Constellation serves the `./static` directory at `/static/` by default, so a file
at `static/img.png` is available from `/static/img.png`:

```go
element.Img(constellation.WebComponent{
    Attributes: map[string]string{"src": "/static/img.png", "alt": "My image"},
})
```

Use `constellation.SetStaticDir("assets")` to serve a different directory, or
`constellation.SetStaticDir("")` to disable automatic serving. See
[Static files](static.md) for URL mapping, custom prefixes, and caveats.

## Adding styles

Read the stylesheet from disk and pass its bytes to `StartServer`:

```go
import (
    "os"

    "github.com/RyannKim327/constellation"
)

func main() {
    css, _ := os.ReadFile("static/styles.css")
    logo, _ := os.ReadFile("static/logo.svg")

    constellation.StartServer(css, logo)
}
```

You can also embed the files with `embed.FS` when you want a single
self-contained binary. See [Styling](styling.md) for details.

## Metadata and favicon

Add `Meta` to an endpoint for page-specific `<meta>` tags, and pass the raw SVG
bytes to `StartServer` so every page gets an embedded icon:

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
            {Name: middleware.DESCRIPTION, Content: "Built with Constellation"},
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

The favicon appears on every rendered page; metadata applies only to the
endpoint that sets it. See [Metadata and favicon](metadata.md) for the full API.

## Database migrations

Set a database in `main` and declare tables as Go structs with `constellation`
tags:

```go
type User struct {
    ID    int64  `constellation:"pk,auto"`
    Email string `constellation:"varchar(255),unique,not null"`
}

func main() {
    constellation.SetDatabase("database.sqlite")
    // ... register endpoints ...
    constellation.StartServer(css, logo)
}
```

Running `constellation migrate` reads the setting and models from your Go source
without executing `main`, then creates or updates the tables. Use `--dry-run` to
preview the SQL. See [Database migrations](migrations.md) for all tag options,
supported databases, and custom `.sql` migrations.

To insert and query rows from your handlers, open the configured database with
`db.Open()`:

```go
import "github.com/RyannKim327/constellation/db"

conn, err := db.Open()
if err != nil {
    log.Fatal(err)
}
defer conn.Close()

user := User{Name: "Alice", Email: "alice@example.com"}
err = db.Insert(conn, &user)
users, err := db.Select[User](conn).Where("name = ?", "Alice").All()
```

The builders also include `db.Update[User]` and `db.Delete[User]`. See
[Querying the database](querying.md) for details.
