// Package schema turns Constellation model structs into SQL table definitions.
// It supports both reflection (for the running app) and go/ast (for the migrate
// command, which reads model source files without executing main).
package schema

import (
	"errors"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// Dialect selects the SQL dialect used when generating statements.
type Dialect string

const (
	SQLite   Dialect = "sqlite"
	Postgres Dialect = "postgres"
	MySQL    Dialect = "mysql"
)

const TagKey = "constellation"

// Field describes one model column.
type Field struct {
	Name       string // Go field name
	Column     string // SQL column name
	Type       string // explicit SQL type from the tag, empty when inferred
	PrimaryKey bool
	Auto       bool
	NotNull    bool
	Nullable   bool
	Unique     bool
	Index      bool
	Default    string // normalized SQL default expression
	HasDefault bool
	goType     string // Go type used to infer the SQL type
}

// Model describes one table derived from a Go struct.
type Model struct {
	Name   string
	Table  string
	Fields []Field
}

var (
	identifierPattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	typePattern       = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_ ]*(\([A-Za-z0-9_, ]+\))?$`)
	numberPattern     = regexp.MustCompile(`^-?[0-9]+(\.[0-9]+)?$`)
	sqlTypeWords      = map[string]bool{
		"int": true, "integer": true, "smallint": true, "bigint": true,
		"tinyint": true, "mediumint": true, "serial": true, "bigserial": true,
		"float": true, "double": true, "double precision": true, "real": true,
		"numeric": true, "decimal": true, "boolean": true, "bool": true,
		"char": true, "varchar": true, "text": true, "tinytext": true,
		"mediumtext": true, "longtext": true, "datetime": true, "timestamp": true,
		"timestamptz": true, "date": true, "time": true, "blob": true,
		"tinyblob": true, "mediumblob": true, "longblob": true, "bytea": true,
		"binary": true, "varbinary": true, "json": true, "jsonb": true, "uuid": true,
	}
)

// ParseStruct builds a Model from a struct value or pointer to a struct.
func ParseStruct(value any) (Model, error) {
	t := reflect.TypeOf(value)
	if t == nil {
		return Model{}, errors.New("model must be a struct, got nil")
	}
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return Model{}, fmt.Errorf("model %s must be a struct", t)
	}

	model := Model{Name: t.Name(), Table: snakeCase(t.Name())}
	if named, ok := value.(interface{ TableName() string }); ok {
		model.Table = named.TableName()
	}

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		if !field.IsExported() || field.Anonymous {
			continue
		}

		tag, ok := modelTag(field.Tag)
		if !ok || tag == "-" {
			continue
		}

		parsed, err := parseField(field.Name, field.Type.String(), tag)
		if err != nil {
			return Model{}, err
		}
		model.Fields = append(model.Fields, parsed)
	}

	if err := model.Validate(); err != nil {
		return Model{}, err
	}
	return model, nil
}

// ParseASTStruct builds a Model from a parsed struct declaration. tableName may
// be empty; when set it overrides the snake_case default.
func ParseASTStruct(name, tableName string, st *ast.StructType) (Model, error) {
	model := Model{Name: name, Table: tableName}
	if model.Table == "" {
		model.Table = snakeCase(name)
	}

	for _, field := range st.Fields.List {
		tag, ok := TagValue(field.Tag)
		if !ok || tag == "-" {
			continue
		}

		typeName := types.ExprString(field.Type)
		for _, fieldName := range field.Names {
			parsed, err := parseField(fieldName.Name, typeName, tag)
			if err != nil {
				return Model{}, fmt.Errorf("%s.%s: %w", name, fieldName.Name, err)
			}
			model.Fields = append(model.Fields, parsed)
		}
	}

	if err := model.Validate(); err != nil {
		return Model{}, fmt.Errorf("%s: %w", name, err)
	}
	return model, nil
}

// Validate checks that a model has usable table, column, and primary key definitions.
func (m Model) Validate() error {
	if !identifierPattern.MatchString(m.Table) {
		return fmt.Errorf("invalid table name %q", m.Table)
	}

	columns := make(map[string]bool, len(m.Fields)+1)
	pks := 0
	autos := 0
	for _, field := range m.Fields {
		if !identifierPattern.MatchString(field.Column) {
			return fmt.Errorf("invalid column name %q", field.Column)
		}
		if columns[field.Column] {
			return fmt.Errorf("duplicate column %q", field.Column)
		}
		columns[field.Column] = true
		if field.PrimaryKey {
			pks++
			if !field.NotNull {
				return fmt.Errorf("primary key column %q must be not null", field.Column)
			}
		}
		if field.Auto {
			autos++
		}
		if field.Nullable && field.NotNull {
			return fmt.Errorf("column %q cannot be both null and not null", field.Column)
		}
		if field.Auto && !isIntegerGoType(field.goType) {
			return fmt.Errorf("column %q uses auto on non-integer type %q", field.Column, field.goType)
		}
	}
	if autos > 1 {
		return errors.New("a model can have at most one auto-incrementing column")
	}
	if pks > 1 && autos > 0 {
		return errors.New("auto-incrementing columns cannot be combined with a composite primary key")
	}
	return nil
}

// HasPrimaryKey reports whether any field is marked as a primary key.
func (m Model) HasPrimaryKey() bool {
	for _, field := range m.Fields {
		if field.PrimaryKey {
			return true
		}
	}
	return false
}

type fieldOptions struct {
	goType     string
	typeName   string
	column     string
	primaryKey bool
	auto       bool
	notNull    bool
	nullable   bool
	unique     bool
	index      bool
	defaultVal string
	hasDefault bool
}

func parseField(goName, goType, tag string) (Field, error) {
	opts, err := parseTag(tag)
	if err != nil {
		return Field{}, fmt.Errorf("%s: %w", goName, err)
	}
	opts.goType = goType

	column := opts.column
	if column == "" {
		column = snakeCase(goName)
	}

	// An auto column is always the primary key.
	if opts.auto {
		opts.primaryKey = true
	}

	// Pointer and sql.Null* types are nullable unless explicitly marked NOT NULL.
	isNullableGo := strings.HasPrefix(goType, "*") || strings.HasPrefix(goType, "sql.Null")
	if isNullableGo {
		opts.nullable = true
	}

	notNull := opts.notNull || (!opts.nullable && !isNullableGo)
	if opts.primaryKey {
		notNull = true
	}

	return Field{
		Name:       goName,
		Column:     column,
		Type:       opts.typeName,
		PrimaryKey: opts.primaryKey,
		Auto:       opts.auto,
		NotNull:    notNull,
		Nullable:   opts.nullable,
		Unique:     opts.unique,
		Index:      opts.index,
		Default:    opts.defaultVal,
		HasDefault: opts.hasDefault,
		goType:     goType,
	}, nil
}

func parseTag(tag string) (fieldOptions, error) {
	var opts fieldOptions

	for _, part := range splitOptions(tag) {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		switch part {
		case "pk":
			opts.primaryKey = true
		case "auto":
			opts.auto = true
		case "not null", "notnull":
			opts.notNull = true
		case "null":
			opts.nullable = true
		case "unique":
			opts.unique = true
		case "index":
			opts.index = true
		default:
			if key, value, ok := strings.Cut(part, ":"); ok {
				switch strings.TrimSpace(key) {
				case "column":
					opts.column = strings.TrimSpace(value)
				case "type":
					opts.typeName = strings.ToUpper(strings.TrimSpace(value))
				case "default":
					opts.defaultVal = sqlDefault(strings.TrimSpace(value))
					opts.hasDefault = true
				default:
					return opts, fmt.Errorf("unknown tag option %q", part)
				}
				continue
			}
			if looksLikeSQLType(part) && (opts.typeName == "" || strings.Contains(part, "(")) {
				opts.typeName = strings.ToUpper(part)
				continue
			}
			return opts, fmt.Errorf("unknown tag option %q", part)
		}
	}

	if opts.typeName != "" && !typePattern.MatchString(opts.typeName) {
		return opts, fmt.Errorf("invalid SQL type %q", opts.typeName)
	}
	return opts, nil
}

// splitOptions splits tag options on commas that are not inside parentheses or quotes.
func splitOptions(tag string) []string {
	var parts []string
	var current strings.Builder
	depth := 0
	var quote rune

	for _, r := range tag {
		switch {
		case quote != 0:
			current.WriteRune(r)
			if r == quote {
				quote = 0
			}
		case r == '\'' || r == '"':
			quote = r
			current.WriteRune(r)
		case r == '(':
			depth++
			current.WriteRune(r)
		case r == ')':
			if depth > 0 {
				depth--
			}
			current.WriteRune(r)
		case r == ',' && depth == 0:
			parts = append(parts, current.String())
			current.Reset()
		default:
			current.WriteRune(r)
		}
	}
	parts = append(parts, current.String())
	return parts
}

func looksLikeSQLType(part string) bool {
	if !typePattern.MatchString(part) {
		return false
	}
	if strings.Contains(part, "(") {
		return true
	}
	base := strings.ToLower(strings.TrimSpace(part))
	return sqlTypeWords[base]
}

func sqlDefault(raw string) string {
	value := strings.TrimSpace(raw)
	if value == "" {
		return "''"
	}
	upper := strings.ToUpper(value)
	if upper == "NULL" || upper == "CURRENT_TIMESTAMP" || upper == "CURRENT_DATE" ||
		upper == "CURRENT_TIME" || upper == "TRUE" || upper == "FALSE" || upper == "NOW()" ||
		numberPattern.MatchString(value) {
		return value
	}
	if len(value) >= 2 && value[0] == '\'' && value[len(value)-1] == '\'' {
		return value
	}
	return "'" + strings.ReplaceAll(value, "'", "''") + "'"
}

func modelTag(tag reflect.StructTag) (string, bool) {
	if value := tag.Get(TagKey); value != "" {
		return value, true
	}
	value := tag.Get("db")
	return value, value != ""
}

// TagValue returns the constellation (or db) struct tag value from a Go AST
// tag literal, if present.
func TagValue(expr *ast.BasicLit) (string, bool) {
	if expr == nil || expr.Kind != token.STRING {
		return "", false
	}
	unquoted, err := strconv.Unquote(expr.Value)
	if err != nil {
		return "", false
	}
	// Accept both `constellation:"..."` and `db:"..."` struct tags.
	for _, key := range []string{TagKey, "db"} {
		if value := reflect.StructTag(unquoted).Get(key); value != "" {
			return value, true
		}
	}
	return "", false
}

func snakeCase(name string) string {
	var out strings.Builder
	runes := []rune(name)
	for i, r := range runes {
		if r == '_' {
			out.WriteRune('_')
			continue
		}
		if i > 0 && isUpper(r) {
			prev := runes[i-1]
			nextLower := i+1 < len(runes) && isLower(runes[i+1])
			acronymEnd := i >= 2 && isUpper(prev) && isUpper(runes[i-2]) && nextLower
			if isLower(prev) || isDigit(prev) || acronymEnd {
				out.WriteRune('_')
			}
		}
		out.WriteRune(unicode.ToLower(r))
	}
	return strings.Trim(out.String(), "_")
}

func isUpper(r rune) bool { return r >= 'A' && r <= 'Z' }
func isLower(r rune) bool { return r >= 'a' && r <= 'z' }
func isDigit(r rune) bool { return r >= '0' && r <= '9' }

func isIntegerGoType(goType string) bool {
	switch strings.TrimPrefix(strings.TrimSpace(goType), "*") {
	case "int", "int8", "int16", "int32", "int64",
		"uint", "uint8", "uint16", "uint32", "uint64",
		"sql.NullInt16", "sql.NullInt32", "sql.NullInt64":
		return true
	default:
		return false
	}
}
