package middleware

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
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

var (
	weblogo    string
	stylesheet string
)

// TODO: SetStylesheet provides the CSS processed by the Tailwind browser runtime.
func SetStylesheet(css string) {
	stylesheet = css
}

func SetFavicon(logo []byte) {
	weblogo = base64.StdEncoding.EncodeToString(logo)
}

func SendApi(w http.ResponseWriter, data map[string]any) {
	json.NewEncoder(w).Encode(data)
}

func WebParser(w http.ResponseWriter, meta []Metadata, title string, html string) (int, error) {
	return WebPage(w, meta, http.StatusOK, title, html)
}

func WebPage(w http.ResponseWriter, meta []Metadata, status int, title string, html string) (int, error) {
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
		  <!-- Constellation -->
		  <!-- A framework developed with Go language -->
  		<!-- Developed by Ryann Kim Sesgundo -->
  		<head>
    		<meta charset="UTF-8">
    		<meta name="viewport" content="width=device-width, initial-scale=1">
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
		`, strings.Join(metadata, " "), title, stylesheet, weblogo, html)
	return w.Write([]byte(_html))
}
