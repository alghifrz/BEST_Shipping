// Command worker runs background jobs. PMS currently has no scheduled legacy checklist job.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	_ "time/tzdata" // ensure Asia/Jakarta is available in minimal containers

	"github.com/diuk-solution/best-fleet/internal/platform/config"
	"github.com/diuk-solution/best-fleet/internal/platform/logging"
	"github.com/diuk-solution/best-fleet/internal/platform/scheduler"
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

	jobs := []scheduler.Job{}

	sched := scheduler.New(log, scheduler.RealClock{}, jobs)

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	log.Info("worker started", "jobs", len(jobs))
	sched.Run(ctx)
	log.Info("worker stopped")
	return nil
}
