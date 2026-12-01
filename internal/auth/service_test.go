package auth_test

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/diuk-solution/best-fleet/internal/auth"
	platformdb "github.com/diuk-solution/best-fleet/internal/platform/db"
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

func TestLoginLogoutRoundTrip(t *testing.T) {
	conn := openTestDB(t)
	ctx := context.Background()
	svc := auth.NewService(conn, time.Hour)

	username := "test.login.user"
	_, _ = conn.ExecContext(ctx, `DELETE FROM sessions WHERE user_id IN (SELECT id FROM users WHERE username = $1)`, username)
	_, _ = conn.ExecContext(ctx, `DELETE FROM users WHERE username = $1`, username)

	user, err := svc.EnsureUser(ctx, username, "secret123", "Tester", auth.RoleAdmin, true)
	if err != nil {
		t.Fatalf("EnsureUser: %v", err)
	}

	token, principal, err := svc.Login(ctx, username, "secret123")
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	if token == "" {
		t.Fatal("expected session token")
	}
	if principal.UserID != user.ID || principal.Role != auth.RoleAdmin {
		t.Fatalf("principal = %+v", principal)
	}

	got, err := svc.PrincipalFromToken(ctx, token)
	if err != nil {
		t.Fatalf("PrincipalFromToken: %v", err)
	}
	if got.Username != username {
		t.Fatalf("username = %q", got.Username)
	}

	if _, _, err := svc.Login(ctx, username, "wrong"); !errors.Is(err, auth.ErrInvalidCredentials) {
		t.Fatalf("wrong password err = %v", err)
	}

	if err := svc.Logout(ctx, token); err != nil {
		t.Fatalf("Logout: %v", err)
	}
	if _, err := svc.PrincipalFromToken(ctx, token); !errors.Is(err, auth.ErrUnauthorized) {
		t.Fatalf("after logout err = %v, want unauthorized", err)
	}
}

func TestHashPasswordRoundTrip(t *testing.T) {
	// EnsureUser path covers bcrypt; unit-check via login after ensure.
	conn := openTestDB(t)
	svc := auth.NewService(conn, time.Minute)
	ctx := context.Background()
	u := "test.hash.user"
	_, _ = conn.ExecContext(ctx, `DELETE FROM sessions WHERE user_id IN (SELECT id FROM users WHERE username = $1)`, u)
	_, _ = conn.ExecContext(ctx, `DELETE FROM users WHERE username = $1`, u)
	if _, err := svc.EnsureUser(ctx, u, "abc", "H", auth.RoleKKM, true); err != nil {
		t.Fatal(err)
	}
	if _, _, err := svc.Login(ctx, u, "abc"); err != nil {
		t.Fatalf("login after hash: %v", err)
	}
}
