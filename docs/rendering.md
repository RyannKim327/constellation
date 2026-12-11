# Rendering

A handler returns the body of the page as a string. The framework supplies the
HTML document around it.

## Handler signature

```go
type HandlerSetup struct {
    Web HandlerWeb // func(r *Request) string
    Api HandlerApi // func(r *Request, w Response)
}
```

Set `Web` to return an HTML body. Return a single element or several joined
strings:

```go
Handler: constellation.HandlerSetup{
    Web: func(r *constellation.Request) string {
        return elements.Main(constellation.WebComponent{
            Class: "page-shell",
            Children: []any{
                elements.H1(constellation.WebComponent{Text: "Hello"}),
                elements.P(constellation.WebComponent{Text: "Built with Go."}),
            },
        })
    },
},
```

## The page wrapper

`middleware.WebParser` takes the endpoint's metadata, title, and body:

```go
WebParser(w http.ResponseWriter, meta []middleware.Metadata, title string, html string) (int, error)
```

It writes the response with a `text/html` content type and these headers:

| Header                      | Value                                      |
| --------------------------- | ------------------------------------------ |
| `X-Content-Type-Options`    | `nosniff`                                  |
| `Referrer-Policy`           | `strict-origin-when-cross-origin`          |
| `X-Frame-Options`           | `DENY`                                     |
| `Content-Security-Policy`   | Restricts scripts, styles, frames, and forms |

The CSP allows inline scripts and styles because the Tailwind browser runtime and
the PWA registration snippet need them. It is a backstop for the escaping rules
below, not a replacement for them. Use
`middleware.SetContentSecurityPolicy` before `StartServer` to relax or replace
the policy; pass an empty string to omit it.

It outputs the document type, `lang="en"`, the page title, `<meta>` tags from
`meta`, the embedded CSS, the favicon link, and the handler body inside a
`<main>` element. The title, metadata values, and favicon are escaped, and the
stylesheet is prevented from closing its `<style>` element early. An empty title
becomes `My Constellation App`.

## Status codes

`middleware.WebPage(w, meta, status, title, html)` writes the same document with
a custom HTTP status code. `WebParser` calls it with `http.StatusOK`; the server
uses `WebPage` with an empty metadata slice for 404 and 403 responses. Passing
`nil` for `meta` also omits the extra `<meta>` tags.

The favicon comes from a separate app-wide setting, so it appears even when no
metadata is supplied. See [Metadata and favicon](metadata.md) for the metadata
fields and the `StartServer(css, logo)` favicon setup.

## Raw HTML

Handlers return strings, so raw HTML works too. Use it only with trusted or
escaped content; the element helpers escape text and attributes for you.

Error pages receive the requested URL path. `r.URL.Path` is attacker-controlled
and `net/http` decodes percent-encoded characters, so a request such as
`/%3Cscript%3E` arrives as `/<script>`. When showing the path, pass it through
`WebComponent.Text` (as `status.Status404` does), never through `Children` or
`elements.Raw`.
