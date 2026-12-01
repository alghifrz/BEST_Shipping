package pms_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/diuk-solution/best-fleet/internal/auth"
	"github.com/diuk-solution/best-fleet/internal/master"
	"github.com/diuk-solution/best-fleet/internal/pms"
)

func TestImportDeckAndCompleteTask(t *testing.T) {
	conn := openTestDB(t)
	ctx := context.Background()
	authSvc := auth.NewService(conn, time.Hour)
	masterSvc := master.NewService(conn)
	svc := pms.NewService(conn)
	username := "test.deck.flow"
	vesselName := "TEST DECK FLOW"

	_, _ = conn.ExecContext(ctx, `DELETE FROM audit_log WHERE actor_label = $1`, username)
	_, _ = conn.ExecContext(ctx, `DELETE FROM pms_executions WHERE done_by_user_id IN (SELECT id FROM users WHERE username = $1)`, username)
	_, _ = conn.ExecContext(ctx, `DELETE FROM user_vessels WHERE user_id IN (SELECT id FROM users WHERE username = $1)`, username)
	_, _ = conn.ExecContext(ctx, `DELETE FROM sessions WHERE user_id IN (SELECT id FROM users WHERE username = $1)`, username)
	_, _ = conn.ExecContext(ctx, `DELETE FROM users WHERE username = $1`, username)
	_, _ = conn.ExecContext(ctx, `DELETE FROM vessel_equipment WHERE vessel_id IN (SELECT id FROM vessels WHERE name = $1)`, vesselName)
	_, _ = conn.ExecContext(ctx, `DELETE FROM vessels WHERE name = $1`, vesselName)

	vessel, err := masterSvc.UpsertVessel(ctx, vesselName, true)
	if err != nil {
		t.Fatal(err)
	}
	user, err := authSvc.EnsureUser(ctx, username, "secret123", "Deck Tester", auth.RoleKKM, true)
	if err != nil {
		t.Fatal(err)
	}
	if err := masterSvc.AssignUserVessel(ctx, user.ID, vessel.ID); err != nil {
		t.Fatal(err)
	}

	rows := dummyDeckRows()
	first, err := svc.ImportDeckTemplates(ctx, rows)
	if err != nil {
		t.Fatal(err)
	}
	if first.Categories != 21 || first.Tasks != 84 {
		t.Fatalf("first import = %+v", first)
	}
	second, err := svc.ImportDeckTemplates(ctx, rows)
	if err != nil {
		t.Fatal(err)
	}
	if second.Categories != 21 || second.Tasks != 84 {
		t.Fatalf("second import = %+v", second)
	}

	actor := auth.Principal{
		UserID: user.ID, Username: username, DisplayName: "Deck Tester",
		Role: auth.RoleKKM, VesselIDs: []string{vessel.ID},
	}
	overview, err := svc.DeckOverview(ctx, actor, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(overview.Categories) != 21 {
		t.Fatalf("categories = %d want 21", len(overview.Categories))
	}
	if overview.Categories[0].Label != "Kategori Dummy 01" {
		t.Fatalf("first category = %s", overview.Categories[0].Label)
	}
	if len(overview.Categories[0].Tasks) != 4 {
		t.Fatalf("first category tasks = %d want 4", len(overview.Categories[0].Tasks))
	}

	task := overview.Categories[0].Tasks[0]
	items := make([]pms.CategoryTaskInput, 0, len(overview.Categories[0].Tasks))
	for _, categoryTask := range overview.Categories[0].Tasks {
		items = append(items, pms.CategoryTaskInput{
			TaskTemplateID: categoryTask.ID,
			Checked:        categoryTask.ID == task.ID,
		})
	}
	err = svc.SaveCategoryChecklist(
		ctx,
		actor,
		overview.Categories[0].ID,
		pms.DeptDeck,
		pms.SaveCategoryInput{Items: items},
	)
	if err != nil {
		t.Fatal(err)
	}
	updated, err := svc.DeckOverview(ctx, actor, "")
	if err != nil {
		t.Fatal(err)
	}
	updatedTask := updated.Categories[0].Tasks[0]
	if updatedTask.Status != "SELESAI" || updatedTask.LastDoneOn == nil || updatedTask.NextDueOn == nil {
		t.Fatalf("completed task = %+v", updatedTask)
	}

	for index := range items {
		items[index].Checked = false
	}
	if err := svc.SaveCategoryChecklist(
		ctx,
		actor,
		overview.Categories[0].ID,
		pms.DeptDeck,
		pms.SaveCategoryInput{Items: items},
	); err != nil {
		t.Fatal(err)
	}
	unchecked, err := svc.DeckOverview(ctx, actor, "")
	if err != nil {
		t.Fatal(err)
	}
	if unchecked.Categories[0].Tasks[0].Status == "SELESAI" {
		t.Fatal("unchecked task should not remain SELESAI")
	}
}

func dummyDeckRows() []pms.DeckImportRow {
	rows := make([]pms.DeckImportRow, 0, 84)
	sourceNo := 0
	for category := 1; category <= 21; category++ {
		for task := 1; task <= 4; task++ {
			sourceNo++
			kind := "DAILY"
			var value *int
			switch task {
			case 2:
				kind = "WEEKLY"
			case 3:
				kind = "WEEKS"
				two := 2
				value = &two
			case 4:
				kind = "MONTHS"
				three := 3
				value = &three
			}
			rows = append(rows, pms.DeckImportRow{
				SourceNo: sourceNo, CategoryOrder: category,
				Category:     fmt.Sprintf("Kategori Dummy %02d", category),
				Description:  fmt.Sprintf("Pekerjaan Dummy %03d", sourceNo),
				IntervalKind: kind, IntervalValue: value,
			})
		}
	}
	return rows
}
