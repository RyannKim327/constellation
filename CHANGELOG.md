# Changelog

All notable changes to Constellation are documented here. The current version is v1.3.4.

## [1.3.4] - 2026-12-11

### Security

- Escaped page titles, `<meta>` values, and the favicon in `middleware.WebPage`, and prevented the inline stylesheet from closing its `<style>` element early.
- Added `X-Content-Type-Options`, `Referrer-Policy`, `X-Frame-Options`, and a Content-Security-Policy to rendered pages, pinned the Tailwind browser build, and added its Subresource Integrity hash. The framework/author disclosure headers were removed.
- Added `constellation.RawHTML` and `elements.Raw` so intentional raw markup is explicit. Plain strings in `Children` remain the compatibility path for nested element helpers; use `WebComponent.Text` for untrusted data.
- Added `Public`, `AuthOnly`, and `AdminOnly` permission names; the previous names remain as aliases.
- Hidden path segments such as `.env` and `.git` are now rejected by the static file route.
- `SetFavicon` now accepts SVG, PNG, JPEG, GIF, WebP, BMP, and ICO images, detects the media type, and writes it into the favicon link. Non-image values are ignored.
- `SendApi` sets `Content-Type: application/json` and reports encoding failures before writing a response.
- The dev server binds to `127.0.0.1` by default (`--host`/`HOST` to change it), skips rewriting encoded or event-stream responses, and caps injected HTML responses at 10 MiB.
- The generated service worker only caches manifest, icon, and `/static/` assets, and clears its caches on a `constellation:clear-cache` message.
- Added request timeouts to `StartServer`.

### Fixed

- Tailwind utilities are generated even when the app stylesheet contains its own `@import` rules, such as a web font. The browser build skips its automatic `@import "tailwindcss"` as soon as any import is present, so the page wrapper now adds the Tailwind import when it is missing.

### Changed

- Global framework state (`Endpoints`, error pages, static directory, stylesheet, PWA config, and favicon) is now synchronised with `sync.RWMutex`.
- Bumped the framework version to v1.3.4.

## [1.3.2] - 2026-12-09

### Fixed

- Automatic static file serving now defaults to the `./static` directory at `/static/`, as documented. Previously it was disabled unless `constellation.SetStaticDir` was called.

### Changed

- Bumped the framework version to v1.3.2.

## [1.3.0] - 2026-12-04

### Added

- `constellation init [--pwa] [--force] [--no-deps] [dir]` scaffolds a starter app with `main.go`, a stylesheet, a logo, and a `.gitignore`. It creates a `go.mod` when none exists and fetches dependencies unless `--no-deps` is set.
- `--pwa` adds a web app manifest, generated PNG icons, a service worker, and a `pwa.go` file that serves them.
- `constellation.SetPWA`/`constellation.PWASettings` add a manifest link, theme color, and service-worker registration to rendered pages.

### Changed

- Bumped the framework version to v1.3.0.

## [1.2.1] - 2026-11-30

### Added

- `constellation dev` command in `cmd/constellation` for starting the hot-reload watcher from an app directory. Install it with `go install github.com/RyannKim327/constellation/cmd/constellation@latest`.

### Changed

- The watcher in `dev/` is now an importable package exposing `Run()` instead of a `main` package.
- Moved the framework code from `main.go` to `constellation.go` so the root package stays a library.

## [1.2.0] - 2026-11-30

### Changed

- `StartServer` now takes the favicon bytes as a second argument: `StartServer(css, logo)`.
- `SetFavicon` moved from `lib/middleware` to the root `constellation` package; `middleware.Favicon` now holds the encoded data.

## [1.1.1] - 2026-11-30

### Changed

- `middleware.SetFavicon` now accepts raw `[]byte` instead of a base64-encoded string.
- Removed the bundled example application (`main.go`, `src/`, and `static/`) so the repository contains only framework packages and docs.

### Added

- `constellation.Version` exposes the current framework version.

## [1.1.0] - 2026-11-29

### Timeline

- 2026-11-24 — Moved packages under `lib/`, added permission checks and the hot-reload development server.
- 2026-11-24 — Added styled 404/403 error pages with correct status codes.
- 2026-11-29 — Added per-page metadata and favicon support.

### Added

- Per-page metadata through `Endpoint.Meta` and `middleware.Metadata`, with `AUTHOR`, `DESCRIPTION`, `GENERATOR`, and `KEYWORDS` names rendered into the `<head>` of web pages.
- Favicon support with `middleware.SetFavicon`, embedding `static/logo.svg` as a base64 data URL in every rendered page.
- Hot-reload development server in `lib/dev`. Run `go run ./lib/dev` to rebuild and refresh open browser tabs when `.go`, `.css`, or `.md` files change.
- Example API and web endpoints under `src/api/` and `src/web/`.
- Element helper example in the getting-started guide.
- `@theme` Tailwindcss support for custom css.
- Styled 404 and 403 pages in `lib/status`, registered with `SetErrorPages`.
- `middleware.WebPage` for writing HTML responses with a custom status code.

### Changed

- `middleware.WebParser` and `middleware.WebPage` now accept a `[]middleware.Metadata` argument; endpoints pass `Endpoint.Meta` and error pages pass an empty slice.
- Moved the framework packages from `src/` to `lib/` and updated imports to `constellation/lib`.
- Added the metadata and favicon guide and updated the README, user guides, and contributor notes for both features and the new layout.
- Unmatched paths and permission denials now render HTML with the correct 404 and 403 status codes.

### Fixed

- Permission checks run before endpoint handlers and return `403 Forbidden` when access is denied.

## [1.0.0] - 2026-11-24

### Added

- Initial standard-library framework with declarative endpoints, HTML helpers, an embedded stylesheet, Tailwind CSS support, and Markdown documentation served at `/docs`.
