package audit_test

import (
	"context"
	"database/sql"
	"os"
	"testing"

	platformdb "github.com/diuk-solution/best-fleet/internal/platform/db"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()

	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is empty; skipping integration test")
	}

	conn, err := platformdb.Open(context.Background(), dsn)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}
