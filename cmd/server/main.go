// Command server runs the HTTP API and (later) serves the web assets.
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/diuk-solution/best-fleet/internal/auth"
	"github.com/diuk-solution/best-fleet/internal/dailyreport"
	"github.com/diuk-solution/best-fleet/internal/master"
	"github.com/diuk-solution/best-fleet/internal/pms"
	"github.com/diuk-solution/best-fleet/internal/platform/config"
	"github.com/diuk-solution/best-fleet/internal/platform/db"
	"github.com/diuk-solution/best-fleet/internal/platform/httpx"
	"github.com/diuk-solution/best-fleet/internal/platform/logging"
	"github.com/go-chi/chi/v5"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "server: %v\n", err)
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

	r := chi.NewRouter()
	r.Use(httpx.RequestID)
	r.Use(httpx.Recover(log))
	r.Use(httpx.AccessLog(log))
	r.Use(httpx.SecurityHeaders)

	r.Get("/healthz", httpx.Healthz(conn))
	registerModules(r, cfg, conn)

	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Info("http server listening", "addr", cfg.HTTPAddr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-sigCh:
		log.Info("shutdown signal received", "signal", sig.String())
	case err := <-errCh:
		if err != nil {
			return fmt.Errorf("listen: %w", err)
		}
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}
	log.Info("http server stopped")
	return nil
}

func registerModules(r chi.Router, cfg config.Config, conn *sql.DB) {
	authSvc := auth.NewService(conn, cfg.SessionTTL)
	auth.Register(r, auth.Deps{
		Service:      authSvc,
		SessionTTL:   cfg.SessionTTL,
		CookieSecure: cfg.CookieSecure,
	})
	auth.RegisterAdmin(r, authSvc)

	masterSvc := master.NewService(conn)
	master.Register(r, authSvc, masterSvc)
	master.RegisterAdmin(r, authSvc, masterSvc)

	dailySvc := dailyreport.NewService(conn)
	dailySvc.SetUploadDir(cfg.UploadDir)
	pmsSvc := pms.NewService(conn)
	// Hanya running hours yang disinkron Daily → PMS (bukan centang tugas).
	dailySvc.SetAfterSubmit(func(ctx context.Context, vesselID, reportDate string) error {
		_ = pmsSvc.DismissDailyMissing(ctx, vesselID, reportDate)
		return pmsSvc.SyncRunningHours(ctx, vesselID, reportDate)
	})
	dailyreport.Register(r, authSvc, dailyreport.Deps{Service: dailySvc})
	pms.Register(r, authSvc, pms.Deps{Service: pmsSvc})
}
