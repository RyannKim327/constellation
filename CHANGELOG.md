# Changelog

All notable changes to Constellation are documented here. The current version is v1.5.1.

## [1.5.1] - 2026-12-27

### Fixed

- `constellation migrate` now uses a dialect-aware placeholder when recording applied migrations (`$1` on PostgreSQL, `?` on SQLite/MySQL). The hardcoded `?` caused `ERROR: syntax error at or near ")" (SQLSTATE 42601)` on PostgreSQL after the migration SQL itself had run.
- The `migrations` tracking table uses `VARCHAR(255)` for `name` on MySQL, where a bare `TEXT` column cannot be part of a primary key.

### Added

- Exported `db.Placeholder` for dialect-specific bind parameter placeholders, with unit tests.

### Changed

- `constellation init` now ignores `.env` in the generated `.gitignore`.
- Bumped the framework version to v1.5.1.

## [1.5.0] - 2026-12-24

Supersedes the published v1.4.0 release, which had bugs and should not be used.

### Added

- `constellation.SetDatabase(dsn)`, `constellation.Database()`, `constellation.RegisterModel(...)`, and `constellation.Models()` in the root package.
- `constellation migrate` in `cmd/constellation` creates and updates tables from Go structs tagged with `constellation:"..."`, reading `SetDatabase` and models from Go source via `go/ast` without executing `main`. Supports SQLite, PostgreSQL (including Neon, Supabase, Aiven), and MySQL (including hosted URLs with TLS), plus extra `.sql` migration files, `--dry-run`, and additive `ALTER TABLE` migrations.
- `db/` package with an ORM-style query API: `db.Open`, `db.OpenDSN`, `db.Insert`, `db.Select[T]` (`Columns`, `Where`, `OrderBy`, `Limit`, `Offset`, `All`, `First`), `db.Update[T]` (`Set`, `SetMap`, `SetStruct`, `Where`, `AllRows`, `Exec`), `db.Delete[T]`, `SQL()`, and `QuoteIdent`. It shares pure-Go SQLite, pgx, and MySQL driver resolution with the CLI.
- `schema/` package for model tag parsing, type inference, and dialect-specific SQL generation.
- [Database migrations](docs/migrations.md) and [Querying the database](docs/querying.md) guides.

### Changed

- Moved CLI flag parsing into `main()` so `cmd/constellation` can be tested.
- Bumped the framework version to v1.5.0. The framework core remains dependency-free; `db/` and the CLI use pure-Go SQL drivers.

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
