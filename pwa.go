package main

import (
	"bytes"
	"embed"
	"io/fs"
	"net/http"
	"time"

	"github.com/RyannKim327/constellation"
)

// PWA assets are embedded at build time and served from the app origin.
//
//go:embed static/manifest.webmanifest static/sw.js static/icon-192.png static/icon-512.png
var pwaAssets embed.FS

func init() {
	registerPWA(pwaAssets)
}

func registerPWA(assets fs.FS) {
	constellation.SetPWA(constellation.PWASettings{
		Manifest:      "/manifest.webmanifest",
		ThemeColor:    "#0b0b0f",
		ServiceWorker: "/sw.js",
	})

	serveAsset(assets, "/manifest.webmanifest", "static/manifest.webmanifest", "application/manifest+json", "public, max-age=3600")
	serveAsset(assets, "/sw.js", "static/sw.js", "text/javascript; charset=utf-8", "no-cache")
	serveAsset(assets, "/icon-192.png", "static/icon-192.png", "image/png", "public, max-age=86400")
	serveAsset(assets, "/icon-512.png", "static/icon-512.png", "image/png", "public, max-age=86400")
}

func serveAsset(assets fs.FS, path, file, contentType, cacheControl string) {
	data, err := fs.ReadFile(assets, file)
	if err != nil {
		panic(err)
	}

	constellation.AddEndpoint(constellation.Endpoint{
		Path:   path,
		Method: constellation.GET,
		Handler: constellation.HandlerSetup{
			Api: func(r *constellation.Request, w constellation.Response) {
				w.Header().Set("Content-Type", contentType)
				w.Header().Set("Cache-Control", cacheControl)
				http.ServeContent(w, (*http.Request)(r), file, time.Time{}, bytes.NewReader(data))
			},
		},
	})
}
