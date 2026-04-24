// dbctl runs database migrations for the cinema backend.
//
// Usage:
//
//	DBCTL_DSN=postgres://cinema:cinema_dev@localhost:5432/cinema?sslmode=disable \
//	    dbctl up
//
// Subcommands mirror `goose`: up, up-by-one, down, down-to, redo, status,
// version, create, fix.
package main

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

const defaultDir = "/app/migrations"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "fatal:", err)
		os.Exit(1)
	}
}

func run() error {
	args := os.Args[1:]
	if len(args) == 0 {
		return fmt.Errorf("usage: dbctl <command> [args...]")
	}

	dsn := os.Getenv("DBCTL_DSN")
	if dsn == "" {
		return fmt.Errorf("DBCTL_DSN env is required")
	}
	dir := os.Getenv("DBCTL_DIR")
	if dir == "" {
		dir = defaultDir
	}

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return fmt.Errorf("open db: %w", err)
	}
	defer db.Close()

	if err := goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf("set dialect: %w", err)
	}

	cmd, cmdArgs := args[0], args[1:]
	if err := goose.Run(cmd, db, dir, cmdArgs...); err != nil {
		return fmt.Errorf("goose %s: %w", cmd, err)
	}
	return nil
}
