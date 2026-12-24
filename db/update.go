package db

import (
	"database/sql"
	"fmt"
	"reflect"
	"sort"
	"strings"

	"github.com/RyannKim327/constellation/schema"
)

// UpdateQuery builds an UPDATE statement for model T. A WHERE clause is
// required unless AllRows is called explicitly.
type UpdateQuery[T any] struct {
	conn      *DB
	info      modelInfo
	sets      []string
	setArgs   []any
	where     []string
	whereArgs []any
	allRows   bool
	err       error
}

// Update starts an UPDATE statement for model T on conn.
func Update[T any](conn *DB) *UpdateQuery[T] {
	info, err := modelFor[T]()
	return &UpdateQuery[T]{conn: conn, info: info, err: err}
}

// Set assigns a value to a model column.
func (q *UpdateQuery[T]) Set(column string, value any) *UpdateQuery[T] {
	if q.err != nil {
		return q
	}
	field, ok := q.info.fieldByName(column)
	if !ok {
		q.err = fmt.Errorf("unknown column %q for model %s", column, q.info.model.Name)
		return q
	}
	q.sets = append(q.sets, schema.QuoteIdent(q.conn.Dialect, field.Column)+" = ?")
	q.setArgs = append(q.setArgs, value)
	return q
}

// SetMap assigns several columns from a map. Keys are applied in sorted order.
func (q *UpdateQuery[T]) SetMap(values map[string]any) *UpdateQuery[T] {
	if q.err != nil {
		return q
	}
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		q.Set(key, values[key])
	}
	return q
}

// SetStruct assigns non-zero fields from model, skipping primary keys.
func (q *UpdateQuery[T]) SetStruct(model T) *UpdateQuery[T] {
	if q.err != nil {
		return q
	}
	v := reflect.ValueOf(model)
	for v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return q
		}
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		q.err = fmt.Errorf("cannot update from %s", v.Type())
		return q
	}
	for _, field := range q.info.model.Fields {
		if field.PrimaryKey || field.Auto {
			continue
		}
		structField := v.FieldByName(field.Name)
		if !structField.IsValid() || structField.IsZero() || !structField.CanInterface() {
			continue
		}
		q.Set(field.Column, structField.Interface())
	}
	return q
}

// Where appends a condition joined with AND. Use '?' placeholders for values.
func (q *UpdateQuery[T]) Where(expr string, args ...any) *UpdateQuery[T] {
	if q.err != nil {
		return q
	}
	if strings.TrimSpace(expr) == "" {
		q.err = fmt.Errorf("empty WHERE condition")
		return q
	}
	q.where = append(q.where, "("+strings.TrimSpace(expr)+")")
	q.whereArgs = append(q.whereArgs, args...)
	return q
}

// AllRows explicitly allows an UPDATE without a WHERE clause.
func (q *UpdateQuery[T]) AllRows() *UpdateQuery[T] {
	q.allRows = true
	return q
}

// SQL renders the UPDATE statement and its argument list.
func (q *UpdateQuery[T]) SQL() (string, []any, error) {
	if q.err != nil {
		return "", nil, q.err
	}
	if q.conn == nil {
		return "", nil, fmt.Errorf("database connection is nil")
	}
	if len(q.sets) == 0 {
		return "", nil, fmt.Errorf("UPDATE requires at least one column to set")
	}
	if len(q.where) == 0 && !q.allRows {
		return "", nil, fmt.Errorf("refusing to update without WHERE; call AllRows() to update every row")
	}

	var builder strings.Builder
	fmt.Fprintf(&builder, "UPDATE %s SET %s", q.info.table(q.conn.Dialect), strings.Join(q.sets, ", "))
	if len(q.where) > 0 {
		fmt.Fprintf(&builder, " WHERE %s", strings.Join(q.where, " AND "))
	}

	args := append(append([]any(nil), q.setArgs...), q.whereArgs...)
	return rebind(q.conn.Dialect, builder.String()), args, nil
}

// Exec runs the UPDATE statement.
func (q *UpdateQuery[T]) Exec() (sql.Result, error) {
	query, args, err := q.SQL()
	if err != nil {
		return nil, err
	}
	return q.conn.Exec(query, args...)
}
