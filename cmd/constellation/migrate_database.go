package main

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	dbpkg "github.com/RyannKim327/constellation/db"
	"github.com/RyannKim327/constellation/schema"
)

type migrationStep struct {
	Name       string
	Statements []string
}

func migrateDatabase(db *sql.DB, info projectInfo, target dbpkg.Target, dryRun bool) error {
	if err := ensureMigrationsTable(db, target.Dialect, dryRun); err != nil {
		return err
	}

	executed, err := executedMigrations(db, dryRun)
	if err != nil {
		return err
	}

	steps, err := buildSteps(info, target)
	if err != nil {
		return err
	}

	// Check for new columns on existing tables (Django-style additive evolution).
	alters, err := buildAlterSteps(db, info, target, dryRun)
	if err != nil {
		return err
	}
	steps = append(steps, alters...)

	sort.SliceStable(steps[:len(steps)-len(alters)], func(i, j int) bool {
		return steps[i].Name < steps[j].Name
	})

	for _, step := range steps {
		if executed[step.Name] {
			fmt.Println("Skipping:", step.Name)
			continue
		}
		if dryRun {
			fmt.Printf("-- %s\n", step.Name)
			for _, statement := range step.Statements {
				fmt.Println(statement + ";")
			}
			fmt.Println()
			continue
		}
		if err := applyStep(db, step, target.Dialect); err != nil {
			return err
		}
		fmt.Println("Migrated:", step.Name)
	}

	return nil
}

func ensureMigrationsTable(db *sql.DB, dialect schema.Dialect, dryRun bool) error {
	if dryRun {
		return nil
	}
	// MySQL does not allow a bare TEXT column in a primary key.
	nameType := "TEXT"
	if dialect == schema.MySQL {
		nameType = "VARCHAR(255)"
	}
	_, err := db.Exec(fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS migrations (
			name %s PRIMARY KEY,
			executed_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`, nameType))
	return err
}

func executedMigrations(db *sql.DB, dryRun bool) (map[string]bool, error) {
	executed := map[string]bool{}
	if dryRun {
		return executed, nil
	}
	rows, err := db.Query("SELECT name FROM migrations")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		executed[name] = true
	}
	return executed, rows.Err()
}

func buildSteps(info projectInfo, target dbpkg.Target) ([]migrationStep, error) {
	var steps []migrationStep
	seq := 0

	for _, model := range info.Models {
		seq++
		statements, err := schema.CreateStatements(model, target.Dialect)
		if err != nil {
			return nil, fmt.Errorf("model %s: %w", model.Name, err)
		}
		steps = append(steps, migrationStep{
			Name:       fmt.Sprintf("%04d_create_%s", seq, model.Table),
			Statements: statements,
		})
	}

	for _, path := range info.SQLFiles {
		seq++
		content, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		statements := splitSQLStatements(string(content))
		if len(statements) == 0 {
			continue
		}
		steps = append(steps, migrationStep{
			Name:       fmt.Sprintf("%04d_%s", seq, filepath.Base(path)),
			Statements: statements,
		})
	}

	return steps, nil
}

func buildAlterSteps(db *sql.DB, info projectInfo, target dbpkg.Target, dryRun bool) ([]migrationStep, error) {
	if dryRun {
		return nil, nil
	}

	var steps []migrationStep
	for _, model := range info.Models {
		columns, exists, err := tableColumns(db, target.Dialect, model.Table)
		if err != nil {
			return nil, err
		}
		if !exists {
			continue
		}

		expected := schema.EffectiveFields(model)
		for _, field := range expected {
			if columns[field.Column] {
				continue
			}
			statement, err := schema.AddColumnStatement(model, field, target.Dialect)
			if err != nil {
				return nil, fmt.Errorf("model %s: %w", model.Name, err)
			}
			steps = append(steps, migrationStep{
				Name:       fmt.Sprintf("alter_%s_%s", model.Table, field.Column),
				Statements: []string{statement},
			})
		}

		for column := range columns {
			found := false
			for _, field := range expected {
				if field.Column == column {
					found = true
					break
				}
			}
			if !found {
				fmt.Printf("Warning: column %s.%s exists in the database but not in model %s\n", model.Table, column, model.Name)
			}
		}
	}
	return steps, nil
}

func migrationsInsertQuery(dialect schema.Dialect) string {
	return "INSERT INTO migrations (name) VALUES (" + dbpkg.Placeholder(dialect, 1) + ")"
}

func applyStep(db *sql.DB, step migrationStep, dialect schema.Dialect) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, statement := range step.Statements {
		if _, err := tx.Exec(statement); err != nil {
			return fmt.Errorf("migration failed (%s): %w", step.Name, err)
		}
	}
	if _, err := tx.Exec(migrationsInsertQuery(dialect), step.Name); err != nil {
		return fmt.Errorf("record migration %s: %w", step.Name, err)
	}
	return tx.Commit()
}

func tableColumns(db *sql.DB, dialect schema.Dialect, table string) (map[string]bool, bool, error) {
	var query string
	var arg any
	switch dialect {
	case schema.Postgres:
		query = "SELECT column_name FROM information_schema.columns WHERE table_schema = current_schema() AND table_name = $1"
		arg = table
	case schema.MySQL:
		query = "SELECT column_name FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = ?"
		arg = table
	default:
		query = fmt.Sprintf("PRAGMA table_info(%s)", schemaQuoteSQLite(table))
	}

	var rows *sql.Rows
	var err error
	if dialect == schema.SQLite {
		rows, err = db.Query(query)
	} else {
		rows, err = db.Query(query, arg)
	}
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()

	columns := map[string]bool{}
	found := false
	for rows.Next() {
		found = true
		if dialect == schema.SQLite {
			var cid int
			var name, colType string
			var notNull, pk int
			var defaultVal sql.NullString
			if err := rows.Scan(&cid, &name, &colType, &notNull, &defaultVal, &pk); err != nil {
				return nil, false, err
			}
			columns[name] = true
			continue
		}
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, false, err
		}
		columns[name] = true
	}
	return columns, found, rows.Err()
}

func schemaQuoteSQLite(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

// splitSQLStatements splits a SQL script into individual statements, ignoring
// semicolons inside string literals, quoted identifiers, and comments.
func splitSQLStatements(content string) []string {
	var statements []string
	var current strings.Builder
	var quote rune
	lineComment := false
	blockComment := false

	runes := []rune(content)
	for i := 0; i < len(runes); i++ {
		r := runes[i]
		next := rune(0)
		if i+1 < len(runes) {
			next = runes[i+1]
		}

		switch {
		case lineComment:
			if r == '\n' {
				lineComment = false
				current.WriteRune('\n')
			}
		case blockComment:
			if r == '*' && next == '/' {
				blockComment = false
				current.WriteString("*/")
				i++
			}
		case quote != 0:
			current.WriteRune(r)
			if r == quote {
				if quote == '\'' && next == '\'' {
					current.WriteRune(next)
					i++
					continue
				}
				quote = 0
			}
		case r == '-' && next == '-':
			lineComment = true
			current.WriteString("--")
			i++
		case r == '/' && next == '*':
			blockComment = true
			current.WriteString("/*")
			i++
		case r == '\'' || r == '"' || r == '`':
			quote = r
			current.WriteRune(r)
		case r == ';':
			if stmt := trimStatement(current.String()); stmt != "" {
				statements = append(statements, stmt)
			}
			current.Reset()
		default:
			current.WriteRune(r)
		}
	}
	if stmt := trimStatement(current.String()); stmt != "" {
		statements = append(statements, stmt)
	}
	return statements
}

func trimStatement(stmt string) string {
	stmt = strings.TrimSpace(stmt)
	// Drop leading comment-only lines so statements start with SQL keywords.
	for {
		lines := strings.SplitN(stmt, "\n", 2)
		trimmed := strings.TrimSpace(lines[0])
		if trimmed == "" || strings.HasPrefix(trimmed, "--") {
			if len(lines) == 1 {
				return ""
			}
			stmt = strings.TrimSpace(lines[1])
			continue
		}
		return stmt
	}
}
