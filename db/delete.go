package db

import (
	"database/sql"
	"fmt"
	"strings"
)

// DeleteQuery builds a DELETE statement for model T. A WHERE clause is
// required unless AllRows is called explicitly.
type DeleteQuery[T any] struct {
	conn      *DB
	info      modelInfo
	where     []string
	whereArgs []any
	allRows   bool
	err       error
}

// Delete starts a DELETE statement for model T on conn.
func Delete[T any](conn *DB) *DeleteQuery[T] {
	info, err := modelFor[T]()
	return &DeleteQuery[T]{conn: conn, info: info, err: err}
}

// Where appends a condition joined with AND. Use '?' placeholders for values.
func (q *DeleteQuery[T]) Where(expr string, args ...any) *DeleteQuery[T] {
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

// AllRows explicitly allows a DELETE without a WHERE clause.
func (q *DeleteQuery[T]) AllRows() *DeleteQuery[T] {
	q.allRows = true
	return q
}

// SQL renders the DELETE statement and its argument list.
func (q *DeleteQuery[T]) SQL() (string, []any, error) {
	if q.err != nil {
		return "", nil, q.err
	}
	if q.conn == nil {
		return "", nil, fmt.Errorf("database connection is nil")
	}
	if len(q.where) == 0 && !q.allRows {
		return "", nil, fmt.Errorf("refusing to delete without WHERE; call AllRows() to delete every row")
	}

	query := "DELETE FROM " + q.info.table(q.conn.Dialect)
	if len(q.where) > 0 {
		query += " WHERE " + strings.Join(q.where, " AND ")
	}
	return rebind(q.conn.Dialect, query), append([]any(nil), q.whereArgs...), nil
}

// Exec runs the DELETE statement.
func (q *DeleteQuery[T]) Exec() (sql.Result, error) {
	query, args, err := q.SQL()
	if err != nil {
		return nil, err
	}
	return q.conn.Exec(query, args...)
}
