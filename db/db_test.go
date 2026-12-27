package db

import (
	"testing"

	"github.com/RyannKim327/constellation/schema"
)

func TestPlaceholder(t *testing.T) {
	tests := []struct {
		dialect schema.Dialect
		index   int
		want    string
	}{
		{schema.Postgres, 1, "$1"},
		{schema.Postgres, 3, "$3"},
		{schema.SQLite, 1, "?"},
		{schema.SQLite, 3, "?"},
		{schema.MySQL, 1, "?"},
		{schema.MySQL, 3, "?"},
	}
	for _, tc := range tests {
		if got := Placeholder(tc.dialect, tc.index); got != tc.want {
			t.Errorf("Placeholder(%q, %d) = %q, want %q", tc.dialect, tc.index, got, tc.want)
		}
	}
}
