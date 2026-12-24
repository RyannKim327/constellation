package db

import (
	"database/sql"
	"fmt"
	"reflect"
	"strings"

	"github.com/RyannKim327/constellation/schema"
)

// SelectQuery builds a SELECT statement for model T.
type SelectQuery[T any] struct {
	conn    *DB
	info    modelInfo
	columns []string
	where   []string
	args    []any
	orderBy []string
	limit   *int
	offset  *int
	err     error
}

// Select starts a query for model T on conn.
func Select[T any](conn *DB) *SelectQuery[T] {
	info, err := modelFor[T]()
	return &SelectQuery[T]{conn: conn, info: info, err: err}
}

// Columns restricts the selected columns. Column names must belong to the model.
func (q *SelectQuery[T]) Columns(names ...string) *SelectQuery[T] {
	if q.err != nil {
		return q
	}
	for _, name := range names {
		field, ok := q.info.fieldByName(name)
		if !ok {
			q.err = fmt.Errorf("unknown column %q for model %s", name, q.info.model.Name)
			return q
		}
		q.columns = append(q.columns, field.Column)
	}
	return q
}

// Where appends a condition joined with AND. Use '?' placeholders for values.
func (q *SelectQuery[T]) Where(expr string, args ...any) *SelectQuery[T] {
	if q.err != nil {
		return q
	}
	if strings.TrimSpace(expr) == "" {
		q.err = fmt.Errorf("empty WHERE condition")
		return q
	}
	q.where = append(q.where, "("+strings.TrimSpace(expr)+")")
	q.args = append(q.args, args...)
	return q
}

// OrderBy accepts comma-separated model columns, each with optional ASC/DESC.
func (q *SelectQuery[T]) OrderBy(expr string) *SelectQuery[T] {
	if q.err != nil {
		return q
	}
	for _, part := range strings.Split(expr, ",") {
		fields := strings.Fields(strings.TrimSpace(part))
		if len(fields) == 0 || len(fields) > 2 {
			q.err = fmt.Errorf("invalid ORDER BY expression %q", part)
			return q
		}
		field, ok := q.info.fieldByName(fields[0])
		if !ok {
			q.err = fmt.Errorf("unknown column %q for model %s", fields[0], q.info.model.Name)
			return q
		}
		direction := ""
		if len(fields) == 2 {
			switch strings.ToUpper(fields[1]) {
			case "ASC", "DESC":
				direction = " " + strings.ToUpper(fields[1])
			default:
				q.err = fmt.Errorf("invalid ORDER BY direction %q", fields[1])
				return q
			}
		}
		q.orderBy = append(q.orderBy, schema.QuoteIdent(q.conn.Dialect, field.Column)+direction)
	}
	return q
}

// Limit caps the number of returned rows.
func (q *SelectQuery[T]) Limit(n int) *SelectQuery[T] {
	if q.err != nil {
		return q
	}
	if n < 0 {
		q.err = fmt.Errorf("negative LIMIT")
		return q
	}
	q.limit = &n
	return q
}

// Offset skips n rows before returning results.
func (q *SelectQuery[T]) Offset(n int) *SelectQuery[T] {
	if q.err != nil {
		return q
	}
	if n < 0 {
		q.err = fmt.Errorf("negative OFFSET")
		return q
	}
	q.offset = &n
	return q
}

// SQL renders the SELECT statement and its argument list.
func (q *SelectQuery[T]) SQL() (string, []any, error) {
	if q.err != nil {
		return "", nil, q.err
	}
	if q.conn == nil {
		return "", nil, fmt.Errorf("database connection is nil")
	}

	columns := q.columns
	if len(columns) == 0 {
		for _, field := range q.info.model.Fields {
			columns = append(columns, field.Column)
		}
	}
	if len(columns) == 0 {
		columns = []string{"id"}
	}
	quoted := make([]string, len(columns))
	for i, column := range columns {
		quoted[i] = schema.QuoteIdent(q.conn.Dialect, column)
	}

	var builder strings.Builder
	fmt.Fprintf(&builder, "SELECT %s FROM %s", strings.Join(quoted, ", "), q.info.table(q.conn.Dialect))
	if len(q.where) > 0 {
		fmt.Fprintf(&builder, " WHERE %s", strings.Join(q.where, " AND "))
	}
	if len(q.orderBy) > 0 {
		fmt.Fprintf(&builder, " ORDER BY %s", strings.Join(q.orderBy, ", "))
	}
	if q.limit != nil {
		fmt.Fprintf(&builder, " LIMIT %d", *q.limit)
	}
	if q.offset != nil {
		fmt.Fprintf(&builder, " OFFSET %d", *q.offset)
	}

	args := append([]any(nil), q.args...)
	return rebind(q.conn.Dialect, builder.String()), args, nil
}

// All executes the query and scans every row into T.
func (q *SelectQuery[T]) All() ([]T, error) {
	query, args, err := q.SQL()
	if err != nil {
		return nil, err
	}

	rows, err := q.conn.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := []T{}
	for rows.Next() {
		value, err := scanRow[T](rows, q.info)
		if err != nil {
			return nil, err
		}
		result = append(result, value)
	}
	return result, rows.Err()
}

// First returns the first matching row, or sql.ErrNoRows when none exist.
func (q *SelectQuery[T]) First() (T, error) {
	one := *q
	limit := 1
	one.limit = &limit

	rows, err := one.All()
	if err != nil {
		var zero T
		return zero, err
	}
	if len(rows) == 0 {
		var zero T
		return zero, sql.ErrNoRows
	}
	return rows[0], nil
}

func scanRow[T any](rows *sql.Rows, info modelInfo) (T, error) {
	var value T
	v := reflect.ValueOf(&value).Elem()
	if v.Kind() == reflect.Pointer {
		v.Set(reflect.New(v.Type().Elem()))
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return value, fmt.Errorf("cannot scan into %s", v.Type())
	}

	columns, err := rows.Columns()
	if err != nil {
		return value, err
	}

	targets := make([]any, len(columns))
	discards := make([]any, len(columns))
	for i, column := range columns {
		field, ok := info.fieldByName(column)
		if !ok {
			// Extra columns (e.g. from a joined raw query) are ignored.
			targets[i] = &discards[i]
			continue
		}
		structField := v.FieldByName(field.Name)
		if !structField.IsValid() || !structField.CanAddr() {
			targets[i] = &discards[i]
			continue
		}
		targets[i] = scanTarget(structField)
	}

	if err := rows.Scan(targets...); err != nil {
		return value, err
	}
	return value, nil
}
