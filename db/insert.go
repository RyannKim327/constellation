package db

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/RyannKim327/constellation/schema"
)

// Insert inserts model into its table and populates an auto-incrementing
// primary key field on model when the database generates one. Fields tagged
// with `default:` that hold their Go zero value are omitted so the database
// default is applied.
func Insert[T any](conn *DB, model *T) error {
	if conn == nil || model == nil {
		return fmt.Errorf("database connection and model must not be nil")
	}
	query, args, autoDest, err := buildInsert(conn, model)
	if err != nil {
		return err
	}

	if autoDest.IsValid() && conn.Dialect == schema.Postgres {
		if autoDest.CanAddr() {
			return conn.QueryRow(query, args...).Scan(autoDest.Addr().Interface())
		}
		_, err := conn.Exec(query, args...)
		return err
	}

	result, err := conn.Exec(query, args...)
	if err != nil {
		return err
	}
	if autoDest.IsValid() && autoDest.CanSet() && isIntegerKind(autoDest.Kind()) {
		if id, err := result.LastInsertId(); err == nil {
			autoDest.SetInt(id)
		}
	}
	return nil
}

func buildInsert[T any](conn *DB, model *T) (string, []any, reflect.Value, error) {
	info, err := modelFor[T]()
	if err != nil {
		return "", nil, reflect.Value{}, err
	}

	value := reflect.ValueOf(model).Elem()
	if value.Kind() == reflect.Pointer {
		if value.IsNil() {
			value.Set(reflect.New(value.Type().Elem()))
		}
		value = value.Elem()
	}
	if value.Kind() != reflect.Struct {
		return "", nil, reflect.Value{}, fmt.Errorf("cannot insert %s", value.Type())
	}

	var columns []string
	var args []any
	var autoDest reflect.Value
	autoOmitted := false

	for _, field := range info.model.Fields {
		structField := value.FieldByName(field.Name)
		if !structField.IsValid() || !structField.CanInterface() {
			continue
		}
		if field.Auto && structField.IsZero() {
			autoOmitted = true
			if info.autoField != nil && structField.CanSet() {
				autoDest = structField
			}
			continue
		}
		if structField.IsZero() && (field.HasDefault || !field.NotNull) {
			// Let the database apply its default or NULL for unset fields.
			continue
		}
		columns = append(columns, schema.QuoteIdent(conn.Dialect, field.Column))
		args = append(args, structField.Interface())
	}

	var builder strings.Builder
	builder.WriteString("INSERT INTO ")
	builder.WriteString(info.table(conn.Dialect))
	if len(columns) > 0 {
		builder.WriteString(" (")
		builder.WriteString(strings.Join(columns, ", "))
		builder.WriteString(") VALUES (")
		placeholders := make([]string, len(args))
		for i := range args {
			placeholders[i] = placeholder(conn.Dialect, i+1)
		}
		builder.WriteString(strings.Join(placeholders, ", "))
		builder.WriteString(")")
	} else if conn.Dialect == schema.MySQL {
		builder.WriteString(" () VALUES ()")
	} else {
		builder.WriteString(" DEFAULT VALUES")
	}

	if conn.Dialect == schema.Postgres && autoOmitted && autoDest.IsValid() {
		builder.WriteString(" RETURNING ")
		builder.WriteString(schema.QuoteIdent(conn.Dialect, info.autoField.Column))
	} else if !autoOmitted {
		autoDest = reflect.Value{}
	}

	return rebind(conn.Dialect, builder.String()), args, autoDest, nil
}

func isIntegerKind(kind reflect.Kind) bool {
	switch kind {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return true
	default:
		return false
	}
}
