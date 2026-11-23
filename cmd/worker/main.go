// Command worker runs background jobs (scheduler), including monthly PMS generation.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/diuk-solution/best-fleet/internal/platform/config"
	"github.com/diuk-solution/best-fleet/internal/platform/db"
	"github.com/diuk-solution/best-fleet/internal/platform/logging"
	"github.com/diuk-solution/best-fleet/internal/platform/scheduler"
	"github.com/diuk-solution/best-fleet/internal/pms"
	_ "github.com/jackc/pgx/v5/stdlib"
	_ "time/tzdata" // ensure Asia/Jakarta is available in minimal containers
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "worker: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load(os.Getenv)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	log := logging.New(os.Stdout, cfg.LogFormat, cfg.LogLevel)

	conn, err := db.Open(context.Background(), cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer conn.Close()

	pmsSvc := pms.NewService(conn)
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		loc = time.FixedZone("WIB", 7*3600)
	}

	jobs := []scheduler.Job{
		{
			Name:     "pms_monthly",
			Schedule: scheduler.MonthlyAt(1, 8, 0, loc),
			Run: func(ctx context.Context) error {
				res, err := pmsSvc.GenerateMonthly(ctx, "")
				if err != nil {
					return err
				}
				log.Info("pms monthly generated",
					"period", res.Period,
					"checklists", res.ChecklistsUpsert,
					"notifications", res.Notifications,
				)
				return nil
			},
		},
	}

	sched := scheduler.New(log, scheduler.RealClock{}, jobs)

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	log.Info("worker started", "jobs", len(jobs))
	sched.Run(ctx)
	log.Info("worker stopped")
	return nil
}
