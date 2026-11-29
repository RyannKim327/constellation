package main

import (
	"embed"
	"encoding/base64"

	constellation "github.com/RyannKim327/constellation/lib"
	"github.com/RyannKim327/constellation/lib/docs"
	"github.com/RyannKim327/constellation/lib/middleware"
	"github.com/RyannKim327/constellation/lib/status"
	api "github.com/RyannKim327/constellation/src/api"
	web "github.com/RyannKim327/constellation/src/web"
)

// StaticFS contains the assets under static, embedded at build time.
//
//go:embed all:static
var StaticFS embed.FS

// DocsFS contains the Markdown documentation, embedded at build time.
//
//go:embed docs
var DocsFS embed.FS

func main() {
	docs.Register(DocsFS)

	constellation.SetErrorPages(constellation.ErrorPages{
		NotFound:  status.Status404,
		Forbidden: status.Status403,
	})

	constellation.AddEndpoint(web.Index)
	constellation.AddEndpoint(api.SampleApi)

	css, err := StaticFS.ReadFile("static/styles.css")
	if err != nil {
		panic(err)
	}

	logo, err := StaticFS.ReadFile("static/logo.svg")
	if err != nil {
		panic(err)
	}

	middleware.SetFavicon(base64.StdEncoding.EncodeToString(logo))
	constellation.StartServer(css)
}
