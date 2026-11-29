# Changelog

All notable changes to Constellation are documented here. The current version is v1.1.0.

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
