package middleware

import (
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

type MetadataName string

const (
	AUTHOR      MetadataName = "author"
	DESCRIPTION MetadataName = "description"
	GENERATOR   MetadataName = "generator"
	KEYWORDS    MetadataName = "keywords"
)

const (
	tailwindVersion = "4"
	tailwindURL     = "https://cdn.jsdelivr.net/npm/@tailwindcss/browser@" + tailwindVersion

	// tailwindImport is written before the app stylesheet. The browser build
	// only adds its own `@import "tailwindcss"` when the stylesheet contains
	// no @import at all, so a stylesheet that imports anything else (web fonts,
	// for example) would otherwise generate no utility classes.
	tailwindImport = "@import \"tailwindcss\";\n"

	defaultContentSecurityPolicy = "default-src 'self'; " +
		"script-src 'self' 'unsafe-inline' https://cdn.jsdelivr.net; " +
		"style-src 'self' 'unsafe-inline'; " +
		"img-src 'self' data:; " +
		"font-src 'self' data:; " +
		"connect-src 'self'; " +
		"object-src 'none'; " +
		"base-uri 'self'; " +
		"frame-ancestors 'none'; " +
		"form-action 'self'"
)

type Metadata struct {
	Name    MetadataName
	Content string
	Charset string
}

type PWAConfig struct {
	Manifest      string
	ThemeColor    string
	ServiceWorker string
}

var (
	stateMu sync.RWMutex

	// Favicon holds the base64-encoded favicon. Prefer SetFaviconData over
	// writing this variable directly so page renders see a consistent value.
	Favicon               string
	faviconType           = "image/svg+xml"
	stylesheet            string
	pwaConfig             PWAConfig
	contentSecurityPolicy = defaultContentSecurityPolicy
)

// SetContentSecurityPolicy overrides the CSP header written by WebPage. Pass
// an empty string to omit the header entirely.
func SetContentSecurityPolicy(policy string) {
	stateMu.Lock()
	contentSecurityPolicy = policy
	stateMu.Unlock()
}

// SetStylesheet provides the CSS processed by the Tailwind browser runtime.
func SetStylesheet(css string) {
	stateMu.Lock()
	stylesheet = css
	stateMu.Unlock()
}

// SetFaviconData stores an already base64-encoded favicon and its media type.
func SetFaviconData(mediaType, encoded string) {
	stateMu.Lock()
	faviconType = mediaType
	Favicon = encoded
	stateMu.Unlock()
}

func SetPWA(config PWAConfig) {
	stateMu.Lock()
	pwaConfig = config
	stateMu.Unlock()
}

// withTailwindImport makes sure the stylesheet imports Tailwind itself. The
// browser build skips its automatic import as soon as the stylesheet contains
// any @import rule, which would silently disable every utility class.
func withTailwindImport(css string) string {
	if hasTailwindImport(css) {
		return css
	}
	return tailwindImport + css
}

func hasTailwindImport(css string) bool {
	normalized := strings.ToLower(strings.Join(strings.Fields(css), " "))
	for _, quote := range []string{`"`, `'`} {
		for _, prefix := range []string{"@import ", "@import url("} {
			if strings.Contains(normalized, prefix+quote+"tailwindcss"+quote) ||
				strings.Contains(normalized, prefix+quote+"tailwindcss/") {
				return true
			}
		}
	}
	return false
}

func SendApi(w http.ResponseWriter, data map[string]any) {
	payload, err := json.Marshal(data)
	if err != nil {
		http.Error(w, "failed to encode JSON response", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, _ = w.Write(append(payload, '\n'))
}

func WebParser(w http.ResponseWriter, meta []Metadata, title string, html string) (int, error) {
	return WebPage(w, meta, http.StatusOK, title, html)
}

func WebPage(w http.ResponseWriter, meta []Metadata, status int, title string, body string) (int, error) {
	stateMu.RLock()
	favicon := Favicon
	faviconMime := faviconType
	css := stylesheet
	pwa := pwaConfig
	csp := contentSecurityPolicy
	stateMu.RUnlock()

	metadata := make([]string, 0, len(meta))
	for _, m := range meta {
		data := "<meta"
		if m.Name != "" {
			data = data + fmt.Sprintf(` name="%s"`, html.EscapeString(string(m.Name)))
		}

		if m.Charset != "" {
			data = data + fmt.Sprintf(` charset="%s"`, html.EscapeString(m.Charset))
		}

		if m.Content != "" {
			data = data + fmt.Sprintf(` content="%s"`, html.EscapeString(m.Content))
		}

		data = data + " >"

		metadata = append(metadata, data)
	}

	pwaTags := []string{}
	if pwa.Manifest != "" {
		pwaTags = append(pwaTags, fmt.Sprintf(`<link rel="manifest" href="%s">`, html.EscapeString(pwa.Manifest)))
	}
	if pwa.ThemeColor != "" {
		pwaTags = append(pwaTags, fmt.Sprintf(`<meta name="theme-color" content="%s">`, html.EscapeString(pwa.ThemeColor)))
	}
	if pwa.ServiceWorker != "" {
		pwaTags = append(pwaTags, fmt.Sprintf(
			`<script>if ("serviceWorker" in navigator) { window.addEventListener("load", function () { navigator.serviceWorker.register(%s); }); }</script>`,
			strconv.Quote(pwa.ServiceWorker),
		))
	}

	if status == 0 {
		status = http.StatusOK
	}

	if title == "" {
		title = "My Constellation App"
	}

	css = withTailwindImport(css)

	// CSS is inserted into a raw-text <style> element. Escaping the "</"
	// sequence keeps the stylesheet from closing the element early without
	// mangling normal CSS.
	css = strings.ReplaceAll(css, "</", "<\\/")

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
	w.Header().Set("X-Frame-Options", "DENY")
	if csp != "" {
		w.Header().Set("Content-Security-Policy", csp)
	}
	w.WriteHeader(status)

	_html := fmt.Sprintf(`<!DOCTYPE html>
<html lang="en">
  
  <!-- Constellation -->
  <!-- A framework developed with Go language -->
  <!-- Developed by Ryann Kim Sesgundo -->
  <head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    %s
    %s
    <title>%s</title>
    <script src="%s"></script>
    <style type="text/tailwindcss">%s</style>
    <link rel="icon" type="%s" href="data:%s;base64,%s">
  </head>
  <body>
    <main>%s</main>
  </body>
</html>
`, strings.Join(metadata, " "), strings.Join(pwaTags, " "), html.EscapeString(title), tailwindURL, css, html.EscapeString(faviconMime), html.EscapeString(faviconMime), html.EscapeString(favicon), body)
	return w.Write([]byte(_html))
}
