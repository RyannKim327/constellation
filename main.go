package main

import (
	"embed"

	api "constellation-web/api"
	docs "constellation-web/docs"
	web "constellation-web/web"

	"github.com/RyannKim327/constellation"
	"github.com/RyannKim327/constellation/status"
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

	constellation.StartServer(css, logo)
}
