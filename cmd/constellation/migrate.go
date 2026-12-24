package main

import (
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/RyannKim327/constellation/db"
	"github.com/RyannKim327/constellation/schema"
)

type migrateOptions struct {
	dir    string
	sqlDir string
	dryRun bool
}

func runMigrate(args []string) error {
	flags := flag.NewFlagSet("migrate", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	flags.Usage = func() {
		out := flags.Output()
		fmt.Fprintln(out, "Usage: constellation migrate [--dir <path>] [--sql-dir <path>] [--dry-run]")
		fmt.Fprintln(out)
		fmt.Fprintln(out, "Creates tables from Go structs tagged with `constellation:\"...\"` in the")
		fmt.Fprintln(out, "database configured with constellation.SetDatabase(...) in your app's main.")
		fmt.Fprintln(out)
		fmt.Fprintln(out, "Flags:")
		flags.PrintDefaults()
	}

	options := migrateOptions{}
	flags.StringVar(&options.dir, "dir", ".", "project root containing main.go and model files")
	flags.StringVar(&options.sqlDir, "sql-dir", "", "directory of extra .sql migration files (default: ./migrations if present)")
	flags.BoolVar(&options.dryRun, "dry-run", false, "print generated SQL without applying it")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() > 0 {
		return fmt.Errorf("migrate accepts no positional arguments")
	}

	root, err := filepath.Abs(options.dir)
	if err != nil {
		return err
	}

	info, err := discoverProject(root, options.sqlDir)
	if err != nil {
		return err
	}
	if info.Database == "" {
		return fmt.Errorf("no constellation.SetDatabase(...) call found in %s; add one in main, e.g. constellation.SetDatabase(\"database.sqlite\")", root)
	}

	target, err := db.Resolve(info.Database)
	if err != nil {
		return err
	}
	// Relative SQLite paths in SetDatabase are relative to the app's root,
	// matching how the app resolves them when started from its own directory.
	if target.Dialect == schema.SQLite &&
		target.DSN != ":memory:" &&
		!filepath.IsAbs(target.DSN) &&
		!strings.HasPrefix(strings.ToLower(target.DSN), "file:") {
		target.DSN = filepath.Join(root, target.DSN)
	}

	if options.dryRun {
		fmt.Printf("Dry run (%s, %s)\n\n", info.Database, target.Dialect)
		return migrateDatabase(nil, info, target, true)
	}

	db, err := sql.Open(target.Driver, target.DSN)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		return fmt.Errorf("connect to %s: %w", info.Database, err)
	}

	fmt.Printf("Migrating %s (%s)\n", info.Database, target.Dialect)
	return migrateDatabase(db, info, target, false)
}
