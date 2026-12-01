// Command migrate applies embedded goose migrations to DATABASE_URL.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/diuk-solution/best-fleet/internal/platform/config"
	"github.com/diuk-solution/best-fleet/internal/platform/db"
	"github.com/diuk-solution/best-fleet/migrations"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "migrate: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: migrate <up|down|status>")
	}
	command := args[0]

	cfg, err := config.Load(os.Getenv)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	ctx := context.Background()
	conn, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer conn.Close()

	goose.SetBaseFS(migrations.FS)
	if err := goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf("set dialect: %w", err)
	}

	switch command {
	case "up":
		if err := goose.Up(conn, "."); err != nil {
			return fmt.Errorf("up: %w", err)
		}
	case "down":
		if err := goose.Down(conn, "."); err != nil {
			return fmt.Errorf("down: %w", err)
		}
	case "status":
		if err := goose.Status(conn, "."); err != nil {
			return fmt.Errorf("status: %w", err)
		}
	default:
		return fmt.Errorf("unknown command %q (want up, down, or status)", command)
	}
	return nil
}
