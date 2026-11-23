package pms_test

import (
	"context"
	"database/sql"
	"os"
	"testing"
	"time"

	"github.com/diuk-solution/best-fleet/internal/auth"
	"github.com/diuk-solution/best-fleet/internal/master"
	platformdb "github.com/diuk-solution/best-fleet/internal/platform/db"
	"github.com/diuk-solution/best-fleet/internal/pms"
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
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

func TestGenerateMonthlyIdempotentAndSubmit(t *testing.T) {
	conn := openTestDB(t)
	ctx := context.Background()
	authSvc := auth.NewService(conn, time.Hour)
	masterSvc := master.NewService(conn)
	svc := pms.NewService(conn)

	username := "test.pms.kkm"
	_, _ = conn.ExecContext(ctx, `DELETE FROM notifications WHERE recipient_user_id IN (SELECT id FROM users WHERE username = $1)`, username)
	_, _ = conn.ExecContext(ctx, `DELETE FROM pms_checklist_items WHERE checklist_id IN (
		SELECT c.id FROM pms_checklists c
		JOIN user_vessels uv ON uv.vessel_id = c.vessel_id
		JOIN users u ON u.id = uv.user_id WHERE u.username = $1
	)`, username)
	_, _ = conn.ExecContext(ctx, `DELETE FROM pms_checklists WHERE vessel_id IN (
		SELECT vessel_id FROM user_vessels uv JOIN users u ON u.id = uv.user_id WHERE u.username = $1
	)`, username)
	_, _ = conn.ExecContext(ctx, `DELETE FROM user_vessels WHERE user_id IN (SELECT id FROM users WHERE username = $1)`, username)
	_, _ = conn.ExecContext(ctx, `DELETE FROM sessions WHERE user_id IN (SELECT id FROM users WHERE username = $1)`, username)
	_, _ = conn.ExecContext(ctx, `DELETE FROM users WHERE username = $1`, username)
	_, _ = conn.ExecContext(ctx, `DELETE FROM vessels WHERE name = $1`, "TEST PMS Vessel")

	if err := svc.SeedTemplates(ctx); err != nil {
		t.Fatalf("SeedTemplates: %v", err)
	}
	v, err := masterSvc.UpsertVessel(ctx, "TEST PMS Vessel", true)
	if err != nil {
		t.Fatal(err)
	}
	u, err := authSvc.EnsureUser(ctx, username, "secret123", "PMS Tester", auth.RoleKKM, true)
	if err != nil {
		t.Fatal(err)
	}
	if err := masterSvc.AssignUserVessel(ctx, u.ID, v.ID); err != nil {
		t.Fatal(err)
	}

	period := time.Now().In(mustWIB()).Format("2006-01")
	first, err := svc.GenerateMonthly(ctx, period)
	if err != nil {
		t.Fatalf("GenerateMonthly: %v", err)
	}
	if first.ChecklistsUpsert < 2 || first.Notifications < 2 {
		t.Fatalf("expected engine+deck checklist+notification, got %+v", first)
	}
	second, err := svc.GenerateMonthly(ctx, period)
	if err != nil {
		t.Fatalf("GenerateMonthly 2: %v", err)
	}
	if second.ChecklistsUpsert != 0 {
		t.Fatalf("expected idempotent zero new checklists, got %+v", second)
	}

	actor := auth.Principal{
		UserID: u.ID, Username: username, DisplayName: "PMS Tester",
		Role: auth.RoleKKM, VesselIDs: []string{v.ID},
	}
	mine, err := svc.ListMine(ctx, actor, 5)
	if err != nil || len(mine) == 0 {
		t.Fatalf("ListMine: %v %+v", err, mine)
	}
	detail, err := svc.GetChecklist(ctx, actor, mine[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	items := make([]pms.ItemInput, 0, len(detail.Items))
	today := time.Now().In(mustWIB()).Format("2006-01-02")
	for _, it := range detail.Items {
		d := today
		items = append(items, pms.ItemInput{ID: it.ID, Status: pms.ItemDone, DoneOn: &d, Notes: "ok"})
	}
	submitted, err := svc.Submit(ctx, actor, detail.ID, pms.SubmitInput{Items: items})
	if err != nil {
		t.Fatalf("Submit: %v", err)
	}
	if submitted.Status != pms.StatusSubmitted {
		t.Fatalf("status = %s", submitted.Status)
	}

	admin := auth.Principal{UserID: u.ID, Username: "admin", Role: auth.RoleAdmin}
	list, err := svc.ListAdmin(ctx, admin, period)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, row := range list {
		if row.ID == detail.ID && row.Status == pms.StatusSubmitted {
			found = true
		}
	}
	if !found {
		t.Fatalf("admin list missing submitted checklist: %+v", list)
	}
}

func mustWIB() *time.Location {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return time.FixedZone("WIB", 7*3600)
	}
	return loc
}
