package constellation

import (
	"encoding/base64"
	"fmt"
	"html"
	"log"
	"net/http"
	"os"

	"github.com/RyannKim327/constellation/middleware"
)

type PWASettings = middleware.PWAConfig

var staticDir = "static"

// SetStaticDir sets the local directory served at /static/.
// Set it to "" to disable automatic static file serving.
func SetStaticDir(dir string) {
	staticDir = dir
}

func SetFavicon(logo []byte) {
	middleware.Favicon = base64.StdEncoding.EncodeToString(logo)
}

func SetPWA(settings PWASettings) {
	middleware.SetPWA(settings)
}

func NewHandler(css []byte) http.Handler {
	serve := http.NewServeMux()

	for _, endpoint := range Endpoints {
		method := endpoint.Method
		if method == "" {
			method = GET
		}
		path := endpoint.Path
		if path == "" {
			path = "/"
		}
		pattern := fmt.Sprintf("%s %s", method, path)
		if path == "/" {
			pattern = fmt.Sprintf("%s /{$}", method)
		}

		serve.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			request := (*Request)(r)

			if !middleware.AccessController(endpoint.Permission, r) {
				handler := errorPages.Forbidden
				if handler == nil {
					handler = forbiddenPage
				}
				middleware.WebPage(w, []middleware.Metadata{}, http.StatusForbidden, "403 · Forbidden", handler(request))
				return
			}

			switch {
			case endpoint.Handler.Api != nil:
				endpoint.Handler.Api(request, w)
			case endpoint.Handler.Web != nil:
				middleware.WebParser(w, endpoint.Meta, endpoint.Title, endpoint.Handler.Web(request))
			}
		})
	}

	if staticDir != "" {
		serve.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir(staticDir))))
	}

	serve.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		handler := errorPages.NotFound
		if handler == nil {
			handler = notFoundPage
		}
		middleware.WebPage(w, []middleware.Metadata{}, http.StatusNotFound, "404 · Page Not Found", handler((*Request)(r)))
	})

	middleware.SetStylesheet(string(css))

	return serve
}

func StartServer(css, logo []byte) {
	SetFavicon(logo)

	serve := NewHandler(css)

	println("System Powering Up")
	println("Powered by Go")
	println("Developed under Master Piece of Paper")
	println("Welcome to Constellation Server")

	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}

	log.Fatal(http.ListenAndServe(":"+port, serve))
}

func notFoundPage(_ *Request) string {
	return defaultErrorPage("404", "Page Not Found", "The page you requested does not exist.")
}

func forbiddenPage(_ *Request) string {
	return defaultErrorPage("403", "Forbidden", "You do not have permission to access this page.")
}

func defaultErrorPage(code, title, message string) string {
	return fmt.Sprintf(
		`<div class="flex flex-col w-dvw h-dvh items-center justify-center"><div class="flex items-center justify-center text-xl"><span class="font-bold">%s</span><span>|</span><span class="font-serif">%s</span></div><span>%s</span></div>`,
		html.EscapeString(code),
		html.EscapeString(title),
		html.EscapeString(message),
	)
}
