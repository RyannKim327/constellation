package constellation

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"html"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/RyannKim327/constellation/middleware"
)

type PWASettings = middleware.PWAConfig

var staticDir = "static"

// SetStaticDir sets the local directory served at /static/.
// Set it to "" to disable automatic static file serving.
func SetStaticDir(dir string) {
	stateMu.Lock()
	staticDir = dir
	stateMu.Unlock()
}

func getStaticDir() string {
	stateMu.RLock()
	defer stateMu.RUnlock()
	return staticDir
}

// SetFavicon stores an image favicon that is embedded into every rendered page.
// SVG, PNG, JPEG, GIF, WebP, BMP, and ICO data are supported. Non-image values
// are ignored so HTML or other file contents cannot be turned into a data-URL
// injection.
func SetFavicon(logo []byte) {
	if len(logo) == 0 {
		middleware.SetFaviconData("", "")
		return
	}

	mediaType := imageMediaType(logo)
	if mediaType == "" {
		log.Println("constellation: SetFavicon ignored a value that is not a supported image")
		return
	}

	middleware.SetFaviconData(mediaType, base64.StdEncoding.EncodeToString(logo))
}

func imageMediaType(logo []byte) string {
	if isSVG(logo) {
		return "image/svg+xml"
	}

	detected := http.DetectContentType(logo)
	if strings.HasPrefix(detected, "image/") {
		if index := strings.IndexByte(detected, ';'); index >= 0 {
			detected = detected[:index]
		}
		return detected
	}

	return ""
}

func isSVG(logo []byte) bool {
	trimmed := bytes.TrimSpace(bytes.TrimPrefix(logo, []byte{0xef, 0xbb, 0xbf}))
	if len(trimmed) == 0 {
		return false
	}
	if strings.HasPrefix(http.DetectContentType(trimmed), "text/html") {
		return false
	}

	lower := bytes.ToLower(trimmed)
	for {
		switch {
		case bytes.HasPrefix(lower, []byte("<?xml")):
			index := bytes.Index(lower, []byte("?>"))
			if index < 0 {
				return false
			}
			lower = bytes.TrimSpace(lower[index+2:])
		case bytes.HasPrefix(lower, []byte("<!--")):
			index := bytes.Index(lower, []byte("-->"))
			if index < 0 {
				return false
			}
			lower = bytes.TrimSpace(lower[index+3:])
		case bytes.HasPrefix(lower, []byte("<!doctype")):
			index := bytes.IndexByte(lower, '>')
			if index < 0 {
				return false
			}
			lower = bytes.TrimSpace(lower[index+1:])
		default:
			if !bytes.HasPrefix(lower, []byte("<svg")) {
				return false
			}
			rest := lower[len("<svg"):]
			return len(rest) == 0 || rest[0] == '>' || rest[0] == '/' || rest[0] == ' ' || rest[0] == '\t' || rest[0] == '\r' || rest[0] == '\n'
		}
	}
}

func SetPWA(settings PWASettings) {
	middleware.SetPWA(settings)
}

func NewHandler(css []byte) http.Handler {
	endpoints := snapshotEndpoints()
	pages := snapshotErrorPages()
	dir := getStaticDir()

	serve := http.NewServeMux()

	for _, endpoint := range endpoints {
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
				handler := pages.Forbidden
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

	if dir != "" {
		serve.Handle("GET /static/", http.StripPrefix("/static/", staticHandler(dir)))
	}

	serve.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		handler := pages.NotFound
		if handler == nil {
			handler = notFoundPage
		}
		middleware.WebPage(w, []middleware.Metadata{}, http.StatusNotFound, "404 · Page Not Found", handler((*Request)(r)))
	})

	middleware.SetStylesheet(string(css))

	return serve
}

// staticHandler serves the static directory but refuses hidden path segments
// such as .env, .git, or editor backup files.
func staticHandler(dir string) http.Handler {
	files := http.FileServer(http.Dir(dir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if hasHiddenPathSegment(r.URL.Path) {
			http.NotFound(w, r)
			return
		}
		files.ServeHTTP(w, r)
	})
}

func hasHiddenPathSegment(name string) bool {
	for _, segment := range strings.Split(name, "/") {
		if len(segment) > 1 && strings.HasPrefix(segment, ".") {
			return true
		}
	}
	return false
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

	server := &http.Server{
		Addr:              net.JoinHostPort(os.Getenv("HOST"), port),
		Handler:           serve,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}

	log.Fatal(server.ListenAndServe())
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
