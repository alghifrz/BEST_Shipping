package pms_test

import (
	"context"
	"database/sql"
	"os"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	platformdb "github.com/diuk-solution/best-fleet/internal/platform/db"
	"github.com/diuk-solution/best-fleet/internal/pms"
)

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is empty; skipping integration test")
	}
	conn, err := platformdb.Open(context.Background(), dsn)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

func TestGenerateMonthlyIsDisabled(t *testing.T) {
	conn := openTestDB(t)
	ctx := context.Background()
	svc := pms.NewService(conn)

	result, err := svc.GenerateMonthly(ctx, "2099-01")
	if err != nil {
		t.Fatalf("GenerateMonthly: %v", err)
	}
	if result.Period != "2099-01" {
		t.Fatalf("period = %s", result.Period)
	}
	if result.ChecklistsUpsert != 0 || result.Notifications != 0 {
		t.Fatalf("legacy monthly generation must be disabled: %+v", result)
	}
}

func mustWIB() *time.Location {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return time.FixedZone("WIB", 7*3600)
	}
	return loc
}
