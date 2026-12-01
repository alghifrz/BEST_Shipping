package dailyreport_test

import (
	"context"
	"database/sql"
	"os"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/diuk-solution/best-fleet/internal/auth"
	"github.com/diuk-solution/best-fleet/internal/dailyreport"
	"github.com/diuk-solution/best-fleet/internal/master"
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

func defaultItems() []dailyreport.ItemInput {
	items := make([]dailyreport.ItemInput, 0, len(dailyreport.ChecklistItems))
	for _, def := range dailyreport.ChecklistItems {
		items = append(items, dailyreport.ItemInput{Code: def.Code, Value: "baik"})
	}
	return items
}

func TestSubmitUpsertAndList(t *testing.T) {
	conn := openTestDB(t)
	ctx := context.Background()
	authSvc := auth.NewService(conn, time.Hour)
	masterSvc := master.NewService(conn)
	svc := dailyreport.NewService(conn)

	username := "test.dr.kkm"
	_, _ = conn.ExecContext(ctx, `DELETE FROM daily_report_items WHERE daily_report_id IN (
		SELECT id FROM daily_reports WHERE submitted_by IN (SELECT id FROM users WHERE username = $1)
	)`, username)
	_, _ = conn.ExecContext(ctx, `DELETE FROM daily_reports WHERE submitted_by IN (SELECT id FROM users WHERE username = $1)`, username)
	_, _ = conn.ExecContext(ctx, `DELETE FROM user_vessels WHERE user_id IN (SELECT id FROM users WHERE username = $1)`, username)
	_, _ = conn.ExecContext(ctx, `DELETE FROM sessions WHERE user_id IN (SELECT id FROM users WHERE username = $1)`, username)
	_, _ = conn.ExecContext(ctx, `DELETE FROM users WHERE username = $1`, username)
	_, _ = conn.ExecContext(ctx, `DELETE FROM vessels WHERE name = $1`, "TEST DR Vessel")

	vessel, err := masterSvc.UpsertVessel(ctx, "TEST DR Vessel", true)
	if err != nil {
		t.Fatalf("UpsertVessel: %v", err)
	}
	user, err := authSvc.EnsureUser(ctx, username, "secret123", "DR Tester", auth.RoleKKM, true)
	if err != nil {
		t.Fatalf("EnsureUser: %v", err)
	}
	if err := masterSvc.AssignUserVessel(ctx, user.ID, vessel.ID); err != nil {
		t.Fatalf("AssignUserVessel: %v", err)
	}

	actor := auth.Principal{
		UserID: user.ID, Username: username, DisplayName: "DR Tester",
		Role: auth.RoleKKM, VesselIDs: []string{vessel.ID},
	}
	today := time.Now().In(mustWIB()).Format("2006-01-02")
	in := dailyreport.SubmitInput{
		VesselID: vessel.ID, ReportDate: today, InspectorName: "Pak Test",
		OperationalStatus: "bisa_berlayar", StatusMe: "baik", StatusAe: "baik", StatusSteering: "baik",
		Items: defaultItems(),
	}

	first, err := svc.Submit(ctx, actor, in)
	if err != nil {
		t.Fatalf("Submit create: %v", err)
	}
	if first.VesselName != "TEST DR Vessel" || first.ReportDate != today {
		t.Fatalf("detail = %+v", first)
	}

	in.InspectorName = "Pak Test Edit"
	in.OperationalStatus = "perlu_pemeriksaan"
	second, err := svc.Submit(ctx, actor, in)
	if err != nil {
		t.Fatalf("Submit update: %v", err)
	}
	if second.ID != first.ID {
		t.Fatalf("expected upsert same id, got %s vs %s", second.ID, first.ID)
	}
	if second.InspectorName != "Pak Test Edit" || second.OperationalStatus != "perlu_pemeriksaan" {
		t.Fatalf("update not applied: %+v", second)
	}

	mine, err := svc.ListMine(ctx, actor, 10)
	if err != nil {
		t.Fatalf("ListMine: %v", err)
	}
	if len(mine) == 0 || mine[0].ID != first.ID {
		t.Fatalf("ListMine = %+v", mine)
	}

	admin := auth.Principal{UserID: user.ID, Username: "admin", Role: auth.RoleAdmin}
	adminList, err := svc.ListAdmin(ctx, admin, today, today, vessel.ID, "", 10)
	if err != nil {
		t.Fatalf("ListAdmin: %v", err)
	}
	if len(adminList) == 0 {
		t.Fatal("expected admin list to include report")
	}

	// Remarks required when Kurang Baik.
	bad := in
	bad.Items = defaultItems()
	bad.Items[0].Value = "kurang_baik"
	if _, err := svc.Submit(ctx, actor, bad); err == nil {
		t.Fatal("expected validation error for missing remarks")
	}
}

func mustWIB() *time.Location {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return time.FixedZone("WIB", 7*3600)
	}
	return loc
}
