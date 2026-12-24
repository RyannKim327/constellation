package constellation

import (
	"strings"
	"sync"

	"github.com/RyannKim327/constellation/schema"
)

var (
	databaseMu  sync.RWMutex
	databaseDSN string
	modelMu     sync.RWMutex
	models      []schema.Model
)

// SetDatabase sets the database connection string used by `constellation migrate`.
// Supported formats include "database.sqlite", "postgres://...", and "mysql://...".
// Call it in main before starting the server; the migrate command reads the call
// from your Go source without executing main.
func SetDatabase(dsn string) {
	databaseMu.Lock()
	defer databaseMu.Unlock()
	databaseDSN = strings.TrimSpace(dsn)
}

// Database returns the configured connection string.
func Database() string {
	databaseMu.RLock()
	defer databaseMu.RUnlock()
	return databaseDSN
}

// RegisterModel registers model structs for runtime introspection. The migrate
// command also discovers tagged structs directly from Go source files, so
// calling RegisterModel is optional when migrating.
func RegisterModel(values ...any) error {
	parsed := make([]schema.Model, 0, len(values))
	for _, value := range values {
		model, err := schema.ParseStruct(value)
		if err != nil {
			return err
		}
		parsed = append(parsed, model)
	}

	modelMu.Lock()
	defer modelMu.Unlock()
	models = append(models, parsed...)
	return nil
}

// Models returns a copy of the models registered with RegisterModel.
func Models() []schema.Model {
	modelMu.RLock()
	defer modelMu.RUnlock()
	out := make([]schema.Model, len(models))
	copy(out, models)
	return out
}
