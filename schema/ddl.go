package schema

import (
	"fmt"
	"strings"
)

// EffectiveFields returns the model's fields including the implicit auto
// primary key "id" added when no field is marked as pk.
func EffectiveFields(m Model) []Field {
	if m.HasPrimaryKey() {
		return append([]Field(nil), m.Fields...)
	}
	return append([]Field{{
		Name:       "ID",
		Column:     "id",
		PrimaryKey: true,
		Auto:       true,
		NotNull:    true,
		goType:     "int64",
	}}, m.Fields...)
}

// CreateStatements returns the SQL statements needed to create a model's table
// and any indexes declared on its fields.
func CreateStatements(m Model, dialect Dialect) ([]string, error) {
	if err := m.Validate(); err != nil {
		return nil, err
	}

	fields := EffectiveFields(m)

	compositePK := 0
	for _, f := range fields {
		if f.PrimaryKey {
			compositePK++
		}
	}

	var defs []string
	for _, f := range fields {
		def, err := columnDef(f, dialect, compositePK > 1, false)
		if err != nil {
			return nil, fmt.Errorf("%s.%s: %w", m.Table, f.Column, err)
		}
		defs = append(defs, def)
	}
	if compositePK > 1 {
		var keys []string
		for _, f := range fields {
			if f.PrimaryKey {
				keys = append(keys, QuoteIdent(dialect, f.Column))
			}
		}
		defs = append(defs, "PRIMARY KEY ("+strings.Join(keys, ", ")+")")
	}

	statements := []string{
		fmt.Sprintf("CREATE TABLE IF NOT EXISTS %s (\n  %s\n)", QuoteIdent(dialect, m.Table), strings.Join(defs, ",\n  ")),
	}

	for _, f := range fields {
		if !f.Index || f.PrimaryKey || f.Unique {
			continue
		}
		indexName := fmt.Sprintf("idx_%s_%s", m.Table, f.Column)
		createIndex := "CREATE INDEX IF NOT EXISTS"
		if dialect == MySQL {
			// MySQL does not support IF NOT EXISTS on CREATE INDEX; the
			// migrations table ensures each statement is executed once.
			createIndex = "CREATE INDEX"
		}
		statements = append(statements, fmt.Sprintf(
			"%s %s ON %s (%s)",
			createIndex,
			QuoteIdent(dialect, indexName),
			QuoteIdent(dialect, m.Table),
			QuoteIdent(dialect, f.Column),
		))
	}

	return statements, nil
}

// AddColumnStatement returns an ALTER TABLE statement for a new column on an
// existing table. Dialect limitations on adding constrained columns are handled
// here so generated migrations do not fail mid-transaction.
func AddColumnStatement(m Model, field Field, dialect Dialect) (string, error) {
	def, err := columnDef(field, dialect, false, true)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s", QuoteIdent(dialect, m.Table), def), nil
}

func columnDef(f Field, dialect Dialect, compositePK, altering bool) (string, error) {
	sqlType, err := resolveType(f, dialect)
	if err != nil {
		return "", err
	}

	// Adding a PRIMARY KEY, AUTOINCREMENT, or UNIQUE column to an existing table
	// is not supported consistently across SQLite, PostgreSQL and MySQL.
	if altering {
		f.PrimaryKey = false
		f.Auto = false
		f.Unique = false
		if dialect == SQLite && f.NotNull {
			// SQLite rejects NOT NULL columns without a constant default and
			// rejects CURRENT_TIMESTAMP as a default in ADD COLUMN.
			if !f.HasDefault || !isConstantDefault(f.Default) {
				f.NotNull = false
			}
		}
	}

	parts := []string{QuoteIdent(dialect, f.Column), sqlType}

	switch {
	case f.Auto && dialect == SQLite:
		if f.PrimaryKey {
			parts[1] = "INTEGER"
		}
		if !compositePK {
			parts = append(parts, "PRIMARY KEY", "AUTOINCREMENT")
		}
	case f.Auto && dialect == Postgres:
		if f.PrimaryKey {
			parts[1] = autoIncrementType(f.goType, dialect)
		}
		if !compositePK {
			parts = append(parts, "PRIMARY KEY")
		}
	case f.Auto && dialect == MySQL:
		parts = append(parts, "AUTO_INCREMENT")
		if f.PrimaryKey && !compositePK {
			parts = append(parts, "PRIMARY KEY")
		}
	case f.PrimaryKey && !compositePK:
		parts = append(parts, "PRIMARY KEY")
	}

	if f.NotNull && !f.PrimaryKey {
		parts = append(parts, "NOT NULL")
	}
	if f.Unique {
		parts = append(parts, "UNIQUE")
	}
	if f.HasDefault {
		parts = append(parts, "DEFAULT", f.Default)
	}
	return strings.Join(parts, " "), nil
}

func resolveType(f Field, dialect Dialect) (string, error) {
	if f.Auto {
		return autoIncrementType(f.goType, dialect), nil
	}
	if f.Type != "" {
		return strings.ToUpper(f.Type), nil
	}

	goType := strings.TrimPrefix(strings.TrimSpace(f.goType), "*")
	switch goType {
	case "int", "int8", "int16", "int32", "int64",
		"uint", "uint8", "uint16", "uint32", "uint64",
		"sql.NullInt16", "sql.NullInt32", "sql.NullInt64":
		switch dialect {
		case Postgres, MySQL:
			return "BIGINT", nil
		default:
			return "INTEGER", nil
		}
	case "float32", "float64", "sql.NullFloat64":
		switch dialect {
		case Postgres:
			return "DOUBLE PRECISION", nil
		case MySQL:
			return "DOUBLE", nil
		default:
			return "REAL", nil
		}
	case "bool", "sql.NullBool":
		if dialect == SQLite {
			return "INTEGER", nil
		}
		return "BOOLEAN", nil
	case "string", "sql.NullString":
		if dialect == MySQL {
			return "VARCHAR(255)", nil
		}
		return "TEXT", nil
	case "time.Time", "sql.NullTime":
		switch dialect {
		case Postgres:
			return "TIMESTAMPTZ", nil
		case MySQL:
			return "DATETIME", nil
		default:
			return "TIMESTAMP", nil
		}
	case "[]byte", "[]uint8":
		switch dialect {
		case Postgres:
			return "BYTEA", nil
		default:
			return "BLOB", nil
		}
	default:
		if f.goType == "" {
			return "", fmt.Errorf("missing Go type")
		}
		return "", fmt.Errorf("cannot infer SQL type from %q; add an explicit type in the constellation tag", f.goType)
	}
}

func autoIncrementType(goType string, dialect Dialect) string {
	switch dialect {
	case Postgres:
		if strings.TrimPrefix(goType, "*") == "int32" ||
			strings.TrimPrefix(goType, "*") == "int" ||
			strings.TrimPrefix(goType, "*") == "int16" {
			return "SERIAL"
		}
		return "BIGSERIAL"
	case MySQL:
		return "BIGINT"
	default:
		return "INTEGER"
	}
}

func isConstantDefault(value string) bool {
	return numberPattern.MatchString(value) ||
		value == "''" ||
		value == "TRUE" ||
		value == "FALSE" ||
		value == "NULL" ||
		strings.EqualFold(value, "true") ||
		strings.EqualFold(value, "false")
}

// QuoteIdent quotes a validated SQL identifier for the given dialect.
func QuoteIdent(dialect Dialect, name string) string {
	if dialect == MySQL {
		return "`" + strings.ReplaceAll(name, "`", "``") + "`"
	}
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}
