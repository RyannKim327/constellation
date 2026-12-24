# Architecture

Constellation is a thin layer over Go's `net/http`. The core never imports the
element helpers or the docs pages; those packages import the core instead.

## Boot sequence

```text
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

`interface.go` defines `Endpoint` and a package-level `Endpoints` slice.
`AddEndpoint` normalizes empty paths to `/`, empty methods to `GET`, and empty
permissions to `Unauthenticated` before appending. Permission values are
enforced by `middleware.AccessController` before the endpoint handler runs.

## Request flow

`main.go` matches the request with `http.ServeMux`, runs
`middleware.AccessController`, calls the endpoint's handler with the request cast
to `*Request`, and passes the returned HTML string and `Endpoint.Meta` to
`middleware.WebParser`. The wrapper writes the full HTML document, the response
headers, the title, `<meta>` tags, the embedded CSS, and the favicon data URL.
404 and 403 responses call `middleware.WebPage` with an empty metadata slice.

## Element rendering

`elements/render.go` contains the shared renderer:

- `Class` and `Attributes` are written as HTML attributes, sorted by name.
- `Text` and attribute values are escaped with `html.EscapeString`.
- Strings in `Children` are inserted as raw HTML.
- Void tags are rendered without a closing tag.

Each helper in the other files is a thin `render("tag", element)` call.

## Migrations

`database.go` holds `SetDatabase` and the runtime model registry; `schema/`
converts Go structs into SQL for SQLite, PostgreSQL, and MySQL using either
reflection (`ParseStruct`) or `go/ast` (`ParseASTStruct`). `constellation migrate`
in `cmd/constellation` parses the project's Go files to find
`constellation.SetDatabase(...)`, tagged structs, `TableName()` methods, and
`RegisterModel` calls without executing `main`. It resolves the driver from the
DSN, generates `CREATE TABLE`/index statements (plus additive `ALTER TABLE`
statements for new fields), and runs each migration and its row in the
`migrations` tracking table inside a transaction. Only the CLI imports the
pure-Go SQLite, pgx, and MySQL drivers through `db.Resolve`; the framework core
stays free of third-party dependencies.

The `db/` package shares `db.Resolve` and opens `*db.DB` (embedding `*sql.DB`)
from `constellation.Database()`. Generic functions `db.Select[T]`,
`db.Insert`, `db.Update[T]`, and `db.Delete[T]` build parameterized SQL from
cached `schema.Model` metadata: WHERE expressions use `?` placeholders that are
rebound to `$N` on PostgreSQL, identifiers are quoted per dialect, and rows are
mapped back into structs by column name. `db/` owns the pure-Go drivers so
applications do not register them manually.

## Documentation pages

`main.go` embeds `docs/` with `go:embed docs` and passes the `embed.FS` to
`docs.Register`. `docs/web.go` reads each Markdown file once at startup,
derives its title and summary, and registers a normal endpoint for it.
`docs/markdown.go` converts the trusted Markdown to HTML with a small
standard-library renderer. Nothing is read from disk while serving requests.
