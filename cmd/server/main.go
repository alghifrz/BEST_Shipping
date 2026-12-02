// Command server runs the HTTP API and serves the built web app (SPA).
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/diuk-solution/best-fleet/internal/auth"
	"github.com/diuk-solution/best-fleet/internal/dailyreport"
	"github.com/diuk-solution/best-fleet/internal/master"
	"github.com/diuk-solution/best-fleet/internal/platform/config"
	"github.com/diuk-solution/best-fleet/internal/platform/db"
	"github.com/diuk-solution/best-fleet/internal/platform/httpx"
	"github.com/diuk-solution/best-fleet/internal/platform/logging"
	"github.com/diuk-solution/best-fleet/internal/pms"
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
	mountWeb(r, cfg, log)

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

func mountWeb(r chi.Router, cfg config.Config, log *slog.Logger) {
	webDir := strings.TrimSpace(cfg.WebDir)
	if webDir == "" {
		log.Info("web spa disabled", "reason", "WEB_DIR empty")
		return
	}
	abs, err := filepath.Abs(webDir)
	if err != nil {
		log.Info("web spa disabled", "web_dir", webDir, "err", err.Error())
		return
	}
	st, err := os.Stat(abs)
	if err != nil || !st.IsDir() {
		log.Info("web spa disabled", "web_dir", abs, "err", "directory not found")
		return
	}
	index := filepath.Join(abs, "index.html")
	if _, err := os.Stat(index); err != nil {
		log.Info("web spa disabled", "web_dir", abs, "err", "index.html missing")
		return
	}
	log.Info("web spa enabled", "web_dir", abs)
	r.Handle("/*", httpx.SPA(abs))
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
	pmsSvc.SetCurrentRHReader(dailySvc)
	pmsSvc.SetVesselRHInRangeReader(dailySvc)
	// Hanya running hours yang disinkron Daily → PMS (bukan centang tugas).
	dailySvc.SetAfterSubmit(func(ctx context.Context, vesselID, reportDate string) error {
		_ = pmsSvc.DismissDailyMissing(ctx, vesselID, reportDate)
		return pmsSvc.SyncRunningHours(ctx, vesselID, reportDate)
	})
	dailyreport.Register(r, authSvc, dailyreport.Deps{Service: dailySvc})
	pms.Register(r, authSvc, pms.Deps{Service: pmsSvc})
}
