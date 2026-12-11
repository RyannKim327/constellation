# Styling

The site stylesheet lives in `static/styles.css` and is passed to `StartServer`
so the page wrapper can inject it into every page.

## Serving static files

By default Constellation serves the `./static` directory at `/static/`. Put an
image at `static/img.png` and reference it from a page. See
[Static files](static.md) for custom directories, URL prefixes, and caching.

```go
elements.Img(constellation.WebComponent{
    Attributes: map[string]string{"src": "/static/img.png", "alt": "My image"},
})
```

Change the directory with `constellation.SetStaticDir("assets")` (served at
`/assets/` is not automatic; the URL stays `/static/` unless you register your
own handler), or disable automatic serving with `constellation.SetStaticDir("")`.

## Loading the stylesheet

For a simple app, read the files from disk:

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

You can also embed assets with `embed.FS` when you want a single self-contained
binary (note: embedded files are bundled at build time, not served as URLs by
default):

```go
import (
    "embed"

    "github.com/RyannKim327/constellation"
)

//go:embed all:static
var StaticFS embed.FS

func main() {
    css, _ := StaticFS.ReadFile("static/styles.css")
    logo, _ := StaticFS.ReadFile("static/logo.svg")
    constellation.StartServer(css, logo)
}
```

`StartServer` calls `middleware.SetStylesheet`, and `middleware.WebParser`
writes that CSS in a `<style type="text/tailwindcss">` block in every page, so
the stylesheet can use Tailwind features. `logo` is base64-embedded as the page
icon; see [Metadata and favicon](metadata.md) for details.

## Tailwind CSS

The page wrapper loads the Tailwind CSS v4 browser build from
`https://cdn.jsdelivr.net/npm/@tailwindcss/browser@4`. The browser build is
meant for development; compile a stylesheet for production.

The wrapper always imports Tailwind for you: if `static/styles.css` does not
already contain `@import "tailwindcss";`, it is added in front of the
stylesheet. This matters because the browser build only adds its own import when
the stylesheet contains no `@import` at all, so a stylesheet that imported
anything else (a web font, for example) would otherwise generate no utility
classes. Do not write the import as `@import("tailwindcss");`; that is not valid
CSS and is ignored.

Add any Tailwind utility class through the `Class` field of a `WebComponent`:

```go
elements.Div(constellation.WebComponent{
    Class: "mx-auto max-w-[1120px] p-8 text-slate-200 md:grid md:grid-cols-2 md:gap-8",
    Children: []any{
        elements.H1(constellation.WebComponent{
            Class: "text-3xl font-bold text-orange-400",
            Text:  "Hello",
        }),
    },
})
```

Define design tokens with `@theme` in `static/styles.css`:

```css
@theme {
  --color-primary: #fb923c;
}
```

This creates utilities such as `bg-primary`, `text-primary`, and
`border-primary`, and keeps `var(--color-primary)` available in custom CSS.
Add more `--color-*`, `--font-*`, or `--breakpoint-*` variables to extend the
theme.

### External stylesheets and fonts

`@import url("https://fonts.googleapis.com/...")` is loaded by the browser, not
by Tailwind. The default Content-Security-Policy only allows styles from the
current origin, so such an import is blocked and the font falls back. Either
self-host the font under `static/` or extend the policy before `StartServer`:

```go
middleware.SetContentSecurityPolicy(
    "default-src 'self'; " +
        "script-src 'self' 'unsafe-inline' https://cdn.jsdelivr.net; " +
        "style-src 'self' 'unsafe-inline' https://fonts.googleapis.com; " +
        "font-src 'self' data: https://fonts.gstatic.com; " +
        "img-src 'self' data:; " +
        "object-src 'none'; base-uri 'self'; frame-ancestors 'none'; form-action 'self'",
)
```

See [Rendering](rendering.md#the-page-wrapper) for the default policy.

Use `Class` for layout and spacing. Edit `static/styles.css` for shared
component styles such as `.page-shell` and `.markdown`. Restart the server, or
run `constellation dev` to reload automatically.

## Existing classes

| Class           | Purpose                                   |
| --------------- | ----------------------------------------- |
| `page-shell`    | Centers the page and sets its width.      |
| `page-nav`      | Top navigation row.                       |
| `page-header`   | Title block for inner pages.              |
| `docs-grid`     | Grid of documentation cards.              |
| `docs-card`     | A card linking to one guide.              |
| `docs-layout`   | Sidebar plus article layout.              |
| `docs-sidebar`  | Sticky list of documents.                 |
| `markdown`      | Styles headings, code, lists, and tables. |
| `page-footer`   | Footer row.                               |
| `status-page`   | Centered layout for 404 and 403 pages.    |
| `status-code`   | Large gradient status number.             |
| `status-actions`| Row of status-page buttons.               |
| `status-path`   | Requested path shown on status pages.     |

Colors are defined as theme variables in `@theme`. Edit `styles.css` and restart
the server, or use `constellation dev` for automatic reloads.
