// Command seed loads dummy demo accounts, vessels, and PMS monthly checklists (no real BEST data).
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/diuk-solution/best-fleet/internal/auth"
	"github.com/diuk-solution/best-fleet/internal/master"
	"github.com/diuk-solution/best-fleet/internal/platform/config"
	"github.com/diuk-solution/best-fleet/internal/platform/db"
	"github.com/diuk-solution/best-fleet/internal/platform/logging"
	"github.com/diuk-solution/best-fleet/internal/pms"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "seed: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load(os.Getenv)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	log := logging.New(os.Stdout, cfg.LogFormat, cfg.LogLevel)

	ctx := context.Background()
	conn, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer conn.Close()

	authSvc := auth.NewService(conn, cfg.SessionTTL)
	masterSvc := master.NewService(conn)
	pmsSvc := pms.NewService(conn)

	vesselA, err := masterSvc.UpsertVessel(ctx, "TB. KAPAL A", true)
	if err != nil {
		return err
	}
	vesselB, err := masterSvc.UpsertVessel(ctx, "TB. KAPAL B", true)
	if err != nil {
		return err
	}

	admin, err := authSvc.EnsureUser(ctx, "admin", "admin123", "Admin Kantor", auth.RoleAdmin, true)
	if err != nil {
		return fmt.Errorf("ensure admin: %w", err)
	}
	kkmA, err := authSvc.EnsureUser(ctx, "kkm.a", "kkm123", "KKM Kapal A", auth.RoleKKM, true)
	if err != nil {
		return fmt.Errorf("ensure kkm.a: %w", err)
	}
	kkmB, err := authSvc.EnsureUser(ctx, "kkm.b", "kkm123", "KKM Kapal B", auth.RoleKKM, true)
	if err != nil {
		return fmt.Errorf("ensure kkm.b: %w", err)
	}

	if err := masterSvc.AssignUserVessel(ctx, kkmA.ID, vesselA.ID); err != nil {
		return err
	}
	if err := masterSvc.AssignUserVessel(ctx, kkmB.ID, vesselB.ID); err != nil {
		return err
	}

	if err := pmsSvc.SeedTemplates(ctx); err != nil {
		return fmt.Errorf("seed pms templates: %w", err)
	}
	gen, err := pmsSvc.GenerateMonthly(ctx, "")
	if err != nil {
		return fmt.Errorf("generate pms monthly: %w", err)
	}

	log.Info("seed complete",
		"admin", admin.Username,
		"kkm", []string{kkmA.Username, kkmB.Username},
		"vessels", []string{vesselA.Name, vesselB.Name},
		"pms_period", gen.Period,
		"pms_checklists", gen.ChecklistsUpsert,
		"pms_notifications", gen.Notifications,
	)
	fmt.Println("Dummy accounts (not real BEST data):")
	fmt.Println("  admin / admin123  (admin)")
	fmt.Println("  kkm.a / kkm123    (KKM → TB. KAPAL A)")
	fmt.Println("  kkm.b / kkm123    (KKM → TB. KAPAL B)")
	fmt.Printf("PMS checklist periode %s disiapkan untuk kapal KKM aktif.\n", gen.Period)
	return nil
}
