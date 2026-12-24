// Package db provides an ORM-style query API built on database/sql and the
// model structs used by `constellation migrate`.
//
// The root constellation package stays free of third-party dependencies; this
// package imports the pure-Go drivers for SQLite, PostgreSQL, and MySQL.
package db

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/RyannKim327/constellation/schema"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/jackc/pgx/v5/stdlib"
	_ "modernc.org/sqlite"
)

// Target describes the database/sql driver, connection string, and SQL dialect
// for a SetDatabase value.
type Target struct {
	Driver  string
	DSN     string
	Dialect schema.Dialect
}

// Resolve detects the driver and dialect from the string given to
// constellation.SetDatabase.
func Resolve(dsn string) (Target, error) {
	trimmed := strings.TrimSpace(dsn)
	if trimmed == "" {
		return Target{}, fmt.Errorf("database setting is empty")
	}

	lower := strings.ToLower(trimmed)
	switch {
	case strings.HasPrefix(lower, "postgres://"), strings.HasPrefix(lower, "postgresql://"),
		strings.HasPrefix(lower, "host=") && strings.Contains(lower, "dbname="):
		return Target{Driver: "pgx", DSN: trimmed, Dialect: schema.Postgres}, nil

	case strings.HasPrefix(lower, "mysql://"):
		converted, err := mysqlDSN(trimmed)
		if err != nil {
			return Target{}, err
		}
		return Target{Driver: "mysql", DSN: converted, Dialect: schema.MySQL}, nil

	case strings.Contains(lower, "@tcp("), strings.Contains(lower, "@unix("):
		return Target{Driver: "mysql", DSN: trimmed, Dialect: schema.MySQL}, nil

	case strings.HasPrefix(lower, "sqlite://"), strings.HasPrefix(lower, "sqlite3://"):
		path := trimmed[strings.Index(trimmed, "://")+3:]
		if path == "" {
			return Target{}, fmt.Errorf("sqlite database path is empty")
		}
		return Target{Driver: "sqlite", DSN: path, Dialect: schema.SQLite}, nil

	case trimmed == ":memory:",
		strings.HasPrefix(lower, "file:"),
		strings.HasSuffix(lower, ".sqlite"),
		strings.HasSuffix(lower, ".sqlite3"),
		strings.HasSuffix(lower, ".db"):
		return Target{Driver: "sqlite", DSN: trimmed, Dialect: schema.SQLite}, nil

	default:
		return Target{}, fmt.Errorf(
			"cannot detect database driver from %q; use a .sqlite/.db path, "+
				"sqlite://<path>, postgres://<url>, or mysql://<url>",
			trimmed,
		)
	}
}

// mysqlDSN converts a mysql:// hosted-database URL into the format used by
// github.com/go-sql-driver/mysql.
func mysqlDSN(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("invalid mysql URL: %w", err)
	}
	if u.Host == "" {
		return "", fmt.Errorf("invalid mysql URL: missing host")
	}

	host := u.Host
	if !strings.Contains(host, ":") {
		host += ":3306"
	}

	var userinfo string
	if u.User != nil {
		userinfo = u.User.Username()
		if password, ok := u.User.Password(); ok {
			userinfo += ":" + password
		}
		if userinfo != "" {
			userinfo += "@"
		}
	}

	query := u.Query()
	if sslmode := query.Get("sslmode"); sslmode != "" {
		query.Del("sslmode")
		if strings.ToLower(sslmode) != "disable" {
			query.Set("tls", "true")
		}
	}

	dsn := fmt.Sprintf("%s%s(%s)%s", userinfo, "tcp", host, u.Path)
	if encoded := query.Encode(); encoded != "" {
		dsn += "?" + encoded
	}
	return dsn, nil
}
