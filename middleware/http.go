package middleware

import (
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"strconv"
	"strings"
)

type MetadataName string

const (
	AUTHOR      MetadataName = "author"
	DESCRIPTION MetadataName = "description"
	GENERATOR   MetadataName = "generator"
	KEYWORDS    MetadataName = "keywords"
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
	Favicon    string
	stylesheet string
	pwaConfig  *PWAConfig
)

// TODO: SetStylesheet provides the CSS processed by the Tailwind browser runtime.
func SetStylesheet(css string) {
	stylesheet = css
}

func SetPWA(config PWAConfig) {
	pwaConfig = &config
}

func SendApi(w http.ResponseWriter, data map[string]any) {
	json.NewEncoder(w).Encode(data)
}

func WebParser(w http.ResponseWriter, meta []Metadata, title string, html string) (int, error) {
	return WebPage(w, meta, http.StatusOK, title, html)
}

func WebPage(w http.ResponseWriter, meta []Metadata, status int, title string, body string) (int, error) {
	metadata := []string{}

	for _, m := range meta {
		data := "<meta"
		if m.Name != "" {
			data = data + fmt.Sprintf(` name="%s"`, m.Name)
		}

		if m.Charset != "" {
			data = data + fmt.Sprintf(` charset="%s"`, m.Charset)
		}

		if m.Content != "" {
			data = data + fmt.Sprintf(` content="%s"`, m.Content)
		}

		data = data + " >"

		metadata = append(metadata, data)
	}

	pwa := []string{}
	if pwaConfig != nil {
		if pwaConfig.Manifest != "" {
			pwa = append(pwa, fmt.Sprintf(`<link rel="manifest" href="%s">`, html.EscapeString(pwaConfig.Manifest)))
		}
		if pwaConfig.ThemeColor != "" {
			pwa = append(pwa, fmt.Sprintf(`<meta name="theme-color" content="%s">`, html.EscapeString(pwaConfig.ThemeColor)))
		}
		if pwaConfig.ServiceWorker != "" {
			pwa = append(pwa, fmt.Sprintf(
				`<script>if ("serviceWorker" in navigator) { window.addEventListener("load", function () { navigator.serviceWorker.register(%s); }); }</script>`,
				strconv.Quote(pwaConfig.ServiceWorker),
			))
		}
	}

	if status == 0 {
		status = http.StatusOK
	}

	if title == "" {
		title = "My Constellation App"
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("X-Powered-By", "Constellation")
	w.Header().Set("Developed-Under", "Master Piece of Paper")
	w.Header().Set("Developed-By", "Ryann Kim Sesgundo")
	w.WriteHeader(status)

	_html := fmt.Sprintf(`<!DOCTYPE html>
		<html lang="en">
		  <!--  ___  _____  _  _  ___  ____  ____  __    __      __   ____  ____  _____  _  _   -->
 			<!-- / __)(  _  )( \( )/ __)(_  _)( ___)(  )  (  )    /__\ (_  _)(_  _)(  _  )( \( )  -->
			<!--( (__  )(_)(  )  ( \__ \  )(   )__)  )(__  )(__  /(__)\  )(   _)(_  )(_)(  )  (   -->
 			<!-- \___)(_____)(_)\_)(___/ (__) (____)(____)(____)(__)(__)(__) (____)(_____)(_)\_)  -->
		  <!-- Constellation -->
		  <!-- A framework developed with Go language -->
  		<!-- Developed by Ryann Kim Sesgundo -->
  		<head>
    		<meta charset="UTF-8">
    		<meta name="viewport" content="width=device-width, initial-scale=1">
    		%s
    		%s
    		<title>%s</title>
    		<script src="https://cdn.jsdelivr.net/npm/@tailwindcss/browser@4"></script>
        <style type="text/tailwindcss">%s</style>
    		<link rel="icon" type="image/*" href="data:image/svg+xml;base64,%s">
  		</head>
  		<body>
    		<main>%s</main>
  		</body>
		</html>
		`, strings.Join(metadata, " "), strings.Join(pwa, " "), title, stylesheet, Favicon, body)
	return w.Write([]byte(_html))
}
