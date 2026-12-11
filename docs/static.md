# Static files

Constellation serves files from a local directory at the `/static/` URL. This is
for images, fonts, downloads, and other assets that should not be embedded into a
page handler.

## Default behavior

The default directory is `./static`, relative to the directory the server runs
from. A file's path inside that directory becomes its URL path:

```text
static/styles.css      -> /static/styles.css
static/logo.svg        -> /static/logo.svg
static/img/hero.png    -> /static/img/hero.png
```

Reference an asset with an absolute URL in a component:

```go
elements.Img(constellation.WebComponent{
    Attributes: map[string]string{
        "src": "/static/img/hero.png",
        "alt": "Hero",
    },
})
```

The leading `/` matters. A relative `src` is resolved against the current page
URL, which breaks on nested routes such as `/docs/routing`.

## Changing the directory

Call `constellation.SetStaticDir` before `StartServer`:

```go
func main() {
    constellation.SetStaticDir("public")
    // ... register endpoints ...

    constellation.StartServer(css, logo)
}
```

With this setting, `public/img/hero.png` is served at `/static/img/hero.png`.
The URL prefix stays `/static/`; only the source directory changes.

Set the directory to `""` to disable automatic static serving:

```go
constellation.SetStaticDir("")
```

The setting is global and is read when `StartServer` creates the handler. Calling
it after the server has started has no effect on the running server.

## Serving a different URL prefix

If the assets must be served from `/assets/` instead of `/static/`, register an
endpoint that delegates to `http.FileServer`:

```go
constellation.AddEndpoint(constellation.Endpoint{
    Path:   "/assets/",
    Method: constellation.GET,
    Handler: constellation.HandlerSetup{
        Api: func(r *constellation.Request, w constellation.Response) {
            http.StripPrefix(
                "/assets/",
                http.FileServer(http.Dir("assets")),
            ).ServeHTTP(w, (*http.Request)(r))
        },
    },
})
```

The same approach works when assets are embedded with `embed.FS`; use
`http.FileServerFS(staticFS)` instead of `http.FileServer(http.Dir(...))`.

## Stylesheets and the favicon

Automatic static serving does not inject a stylesheet or favicon into pages.
Those still come from the values passed to `StartServer`:

```go
css, _ := os.ReadFile("static/styles.css")
logo, _ := os.ReadFile("static/logo.svg")

constellation.StartServer(css, logo)
```

`styles.css` and `logo.svg` are also available at `/static/styles.css` and
`/static/logo.svg` once the directory is served, but the page wrapper only uses
the bytes passed to `StartServer`. See [Styling](styling.md) for the stylesheet
setup and [Metadata and favicon](metadata.md) for the icon.

## Content types and caching

Files are served by Go's standard `http.FileServer`, so content types are
detected from the file extension. It sends `Last-Modified` and supports
conditional requests, but it does not set `Cache-Control`. Add cache headers in
front of the server or in a custom endpoint when you need long-lived caching for
fingerprinted assets.

## Things to keep in mind

- Everything inside the static directory is publicly readable. Do not put
  secrets, configuration files, or source files there. Hidden path segments
  (names beginning with `.`, such as `.env` or `.git`) are rejected with `404`,
  but that is a safety net rather than permission control.
- Directory listings are enabled by the standard file server. If that is not
  wanted, serve an `embed.FS` or wrap the handler to reject directory requests.
- The directory is resolved from the process working directory. Run the server
  from the project root, or pass an absolute path to `SetStaticDir`.
- Only `GET` (and `HEAD`) requests are handled by the built-in static route.
