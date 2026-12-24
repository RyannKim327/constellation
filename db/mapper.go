package db

import (
	"database/sql"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"time"
)

var (
	scannerType = reflect.TypeOf((*sql.Scanner)(nil)).Elem()
	timeType    = reflect.TypeOf(time.Time{})
)

// scanTarget returns a value suitable for Rows.Scan for the given struct field.
func scanTarget(field reflect.Value) any {
	if field.CanAddr() && field.Addr().Type().Implements(scannerType) {
		return field.Addr().Interface()
	}
	if field.Kind() == reflect.Pointer {
		// database/sql allocates the pointee for non-NULL values and sets nil
		// when scanning NULL into a pointer-to-pointer destination.
		return field.Addr().Interface()
	}
	if field.Type() == timeType {
		return &timeScanner{dest: field.Addr().Interface().(*time.Time)}
	}
	if field.Kind() == reflect.Bool {
		return &boolScanner{dest: field.Addr().Interface().(*bool)}
	}
	return field.Addr().Interface()
}

type boolScanner struct {
	dest *bool
}

func (s *boolScanner) Scan(src any) error {
	switch value := src.(type) {
	case nil:
		*s.dest = false
		return nil
	case bool:
		*s.dest = value
		return nil
	case int64:
		*s.dest = value != 0
		return nil
	case float64:
		*s.dest = value != 0
		return nil
	case string:
		return s.scanString(value)
	case []byte:
		return s.scanString(string(value))
	default:
		return fmt.Errorf("cannot scan %T into bool", src)
	}
}

func (s *boolScanner) scanString(value string) error {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "1", "t", "true", "y", "yes":
		*s.dest = true
		return nil
	case "0", "f", "false", "n", "no", "":
		*s.dest = false
		return nil
	default:
		_, err := strconv.ParseBool(value)
		return err
	}
}

type timeScanner struct {
	dest *time.Time
}

var timeLayouts = []string{
	time.RFC3339Nano,
	time.RFC3339,
	"2006-01-02 15:04:05.999999999-07:00",
	"2006-01-02 15:04:05.999999999Z07:00",
	"2006-01-02 15:04:05.999999999",
	"2006-01-02 15:04:05",
	"2006-01-02",
}

func (s *timeScanner) Scan(src any) error {
	switch value := src.(type) {
	case nil:
		*s.dest = time.Time{}
		return nil
	case time.Time:
		*s.dest = value
		return nil
	case string:
		return s.parse(value)
	case []byte:
		return s.parse(string(value))
	default:
		return fmt.Errorf("cannot scan %T into time.Time", src)
	}
}

func (s *timeScanner) parse(value string) error {
	for _, layout := range timeLayouts {
		if parsed, err := time.Parse(layout, value); err == nil {
			*s.dest = parsed
			return nil
		}
	}
	return fmt.Errorf("cannot parse %q into time.Time", value)
}
