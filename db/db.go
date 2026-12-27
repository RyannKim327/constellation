package db

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"reflect"
	"strings"
	"sync"

	"github.com/RyannKim327/constellation"
	"github.com/RyannKim327/constellation/schema"
)

// DB wraps a database/sql connection with the dialect inferred from
// constellation.SetDatabase. The embedded *sql.DB provides Exec, Query,
// QueryRow, Begin, Close, and the other standard methods.
type DB struct {
	*sql.DB
	Dialect schema.Dialect
	DSN     string
}

// Open connects to the database configured with constellation.SetDatabase.
func Open() (*DB, error) {
	return OpenDSN(constellation.Database())
}

// OpenDSN connects to the database described by dsn, independently of the
// framework setting.
func OpenDSN(dsn string) (*DB, error) {
	target, err := Resolve(dsn)
	if err != nil {
		return nil, err
	}
	connection := target.DSN
	if target.Dialect == schema.SQLite &&
		connection != ":memory:" &&
		!filepath.IsAbs(connection) &&
		!strings.HasPrefix(strings.ToLower(connection), "file:") {
		// Relative SQLite paths are relative to the app's working directory.
		connection, err = filepath.Abs(connection)
		if err != nil {
			return nil, err
		}
	}

	sqlDB, err := sql.Open(target.Driver, connection)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	if err := sqlDB.Ping(); err != nil {
		sqlDB.Close()
		return nil, fmt.Errorf("connect to %s: %w", dsn, err)
	}
	return &DB{DB: sqlDB, Dialect: target.Dialect, DSN: dsn}, nil
}

// QuoteIdent quotes a SQL identifier for the connection's dialect. Use it when
// interpolating table or column names into raw SQL statements.
func (d *DB) QuoteIdent(name string) (string, error) {
	if !isIdentifier(name) {
		return "", fmt.Errorf("invalid SQL identifier %q", name)
	}
	return schema.QuoteIdent(d.Dialect, name), nil
}

func isIdentifier(name string) bool {
	if name == "" {
		return false
	}
	for i, r := range name {
		letter := (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || r == '_'
		digit := r >= '0' && r <= '9'
		if i == 0 && !letter {
			return false
		}
		if i > 0 && !letter && !digit {
			return false
		}
	}
	return true
}

// rebind converts '?' placeholders into '$1', '$2', ... for PostgreSQL while
// leaving question marks inside string literals and comments untouched.
func rebind(dialect schema.Dialect, query string) string {
	if dialect != schema.Postgres {
		return query
	}

	var out strings.Builder
	var quote rune
	lineComment := false
	blockComment := false
	index := 0

	runes := []rune(query)
	for i := 0; i < len(runes); i++ {
		r := runes[i]
		next := rune(0)
		if i+1 < len(runes) {
			next = runes[i+1]
		}

		switch {
		case lineComment:
			out.WriteRune(r)
			if r == '\n' {
				lineComment = false
			}
		case blockComment:
			out.WriteRune(r)
			if r == '*' && next == '/' {
				out.WriteRune(next)
				blockComment = false
				i++
			}
		case quote != 0:
			out.WriteRune(r)
			if r == quote {
				quote = 0
			}
		case r == '-' && next == '-':
			lineComment = true
			out.WriteString("--")
			i++
		case r == '/' && next == '*':
			blockComment = true
			out.WriteString("/*")
			i++
		case r == '\'' || r == '"' || r == '`':
			quote = r
			out.WriteRune(r)
		case r == '?':
			index++
			fmt.Fprintf(&out, "$%d", index)
		default:
			out.WriteRune(r)
		}
	}
	return out.String()
}

// Placeholder returns the bind parameter placeholder for the given dialect at
// the 1-based index (e.g. "$1" for PostgreSQL, "?" for SQLite and MySQL).
func Placeholder(dialect schema.Dialect, index int) string {
	if dialect == schema.Postgres {
		return fmt.Sprintf("$%d", index)
	}
	return "?"
}

type modelInfo struct {
	model        schema.Model
	columns      map[string]schema.Field // lowercase column -> field
	autoField    *schema.Field
	primaryField *schema.Field
}

var modelCache sync.Map // reflect.Type -> modelInfo

// modelFor returns the schema and field lookup for T, parsed once per type.
func modelFor[T any]() (modelInfo, error) {
	var zero T
	t := reflect.TypeOf(zero)
	if t == nil {
		return modelInfo{}, fmt.Errorf("model type must not be nil")
	}
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return modelInfo{}, fmt.Errorf("model %s must be a struct", t)
	}

	if cached, ok := modelCache.Load(t); ok {
		return cached.(modelInfo), nil
	}

	model, err := schema.ParseStruct(reflect.New(t).Interface())
	if err != nil {
		return modelInfo{}, err
	}

	info := modelInfo{
		model:   model,
		columns: make(map[string]schema.Field, len(model.Fields)),
	}
	for i := range model.Fields {
		field := model.Fields[i]
		info.columns[strings.ToLower(field.Column)] = field
		if field.Auto {
			auto := field
			info.autoField = &auto
		}
		if field.PrimaryKey {
			pk := field
			info.primaryField = &pk
		}
	}
	modelCache.Store(t, info)
	return info, nil
}

func (m modelInfo) fieldByName(name string) (schema.Field, bool) {
	field, ok := m.columns[strings.ToLower(name)]
	return field, ok
}

func (m modelInfo) table(dialect schema.Dialect) string {
	return schema.QuoteIdent(dialect, m.model.Table)
}
