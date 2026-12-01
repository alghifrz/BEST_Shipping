package pms_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/diuk-solution/best-fleet/internal/auth"
	"github.com/diuk-solution/best-fleet/internal/master"
	"github.com/diuk-solution/best-fleet/internal/pms"
	"github.com/diuk-solution/best-fleet/internal/pms/seed"
)

func TestSeedEngineTemplatesAndVesselCounts(t *testing.T) {
	conn := openTestDB(t)
	ctx := context.Background()
	masterSvc := master.NewService(conn)
	svc := pms.NewService(conn)

	if err := svc.SeedEngineTemplates(ctx); err != nil {
		t.Fatalf("SeedEngineTemplates: %v", err)
	}

	counts, err := svc.EngineTemplateCounts(ctx)
	if err != nil {
		t.Fatalf("EngineTemplateCounts: %v", err)
	}
	for code, want := range seed.ExpectedTaskCounts {
		got := counts[code]
		if got.Tasks != want {
			t.Errorf("%s tasks: got %d want %d", code, got.Tasks, want)
		}
	}
	if counts[seed.TypeMainEngine].Advisory != 0 {
		t.Errorf("MAIN_ENGINE advisory: got %d want 0", counts[seed.TypeMainEngine].Advisory)
	}
	if err := svc.SeedEngineTemplates(ctx); err != nil {
		t.Fatalf("SeedEngineTemplates second run: %v", err)
	}
	countsAfter, err := svc.EngineTemplateCounts(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for code, want := range seed.ExpectedTaskCounts {
		if countsAfter[code].Tasks != want {
			t.Errorf("%s tasks after second seed: got %d want %d", code, countsAfter[code].Tasks, want)
		}
	}

	vA, err := masterSvc.UpsertVessel(ctx, "TEST ENGINE KAPAL A", true)
	if err != nil {
		t.Fatal(err)
	}
	vB, err := masterSvc.UpsertVessel(ctx, "TEST ENGINE KAPAL B", true)
	if err != nil {
		t.Fatal(err)
	}
	vC, err := masterSvc.UpsertVessel(ctx, "TEST ENGINE KAPAL C", true)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{vA.ID, vB.ID, vC.ID} {
		_, _ = conn.ExecContext(ctx, `DELETE FROM pms_executions WHERE vessel_equipment_id IN (SELECT id FROM vessel_equipment WHERE vessel_id = $1)`, id)
		_, _ = conn.ExecContext(ctx, `DELETE FROM vessel_equipment WHERE vessel_id = $1`, id)
	}

	if err := svc.SeedVesselEquipment(ctx, vA.ID, true); err != nil {
		t.Fatalf("SeedVesselEquipment A: %v", err)
	}
	if err := svc.SeedVesselEquipment(ctx, vB.ID, false); err != nil {
		t.Fatalf("SeedVesselEquipment B: %v", err)
	}
	if err := svc.SeedVesselEquipment(ctx, vC.ID, false); err != nil {
		t.Fatalf("SeedVesselEquipment C: %v", err)
	}

	nA, err := svc.CountActiveEngineTasks(ctx, vA.ID)
	if err != nil {
		t.Fatal(err)
	}
	nB, err := svc.CountActiveEngineTasks(ctx, vB.ID)
	if err != nil {
		t.Fatal(err)
	}
	nC, err := svc.CountActiveEngineTasks(ctx, vC.ID)
	if err != nil {
		t.Fatal(err)
	}
	if nA != 143 {
		t.Errorf("KAPAL A tasks: got %d want 143", nA)
	}
	if nB != 124 {
		t.Errorf("KAPAL B tasks: got %d want 124", nB)
	}
	if nC != 124 {
		t.Errorf("KAPAL C tasks: got %d want 124", nC)
	}

	// Idempotent: second seed does not duplicate equipment.
	if err := svc.SeedVesselEquipment(ctx, vA.ID, true); err != nil {
		t.Fatalf("SeedVesselEquipment A again: %v", err)
	}
	nA2, _ := svc.CountActiveEngineTasks(ctx, vA.ID)
	if nA2 != 143 {
		t.Errorf("after re-seed A: got %d want 143", nA2)
	}
}

func TestEngineOverviewAndCompleteTask(t *testing.T) {
	conn := openTestDB(t)
	ctx := context.Background()
	authSvc := auth.NewService(conn, time.Hour)
	masterSvc := master.NewService(conn)
	svc := pms.NewService(conn)
	username := "test.engine.flow"
	vesselName := "TEST ENGINE FLOW"

	_, _ = conn.ExecContext(ctx, `DELETE FROM audit_log WHERE actor_label = $1`, username)
	_, _ = conn.ExecContext(ctx, `DELETE FROM pms_executions WHERE done_by_user_id IN (SELECT id FROM users WHERE username = $1)`, username)
	_, _ = conn.ExecContext(ctx, `DELETE FROM user_vessels WHERE user_id IN (SELECT id FROM users WHERE username = $1)`, username)
	_, _ = conn.ExecContext(ctx, `DELETE FROM sessions WHERE user_id IN (SELECT id FROM users WHERE username = $1)`, username)
	_, _ = conn.ExecContext(ctx, `DELETE FROM users WHERE username = $1`, username)
	_, _ = conn.ExecContext(ctx, `DELETE FROM vessel_equipment WHERE vessel_id IN (SELECT id FROM vessels WHERE name = $1)`, vesselName)
	_, _ = conn.ExecContext(ctx, `DELETE FROM vessels WHERE name = $1`, vesselName)

	if err := svc.SeedEngineTemplates(ctx); err != nil {
		t.Fatal(err)
	}
	vessel, err := masterSvc.UpsertVessel(ctx, vesselName, true)
	if err != nil {
		t.Fatal(err)
	}
	user, err := authSvc.EnsureUser(ctx, username, "secret123", "Engine Tester", auth.RoleKKM, true)
	if err != nil {
		t.Fatal(err)
	}
	if err := masterSvc.AssignUserVessel(ctx, user.ID, vessel.ID); err != nil {
		t.Fatal(err)
	}
	if err := svc.SeedVesselEquipment(ctx, vessel.ID, false); err != nil {
		t.Fatal(err)
	}
	actor := auth.Principal{
		UserID: user.ID, Username: username, DisplayName: "Engine Tester",
		Role: auth.RoleKKM, VesselIDs: []string{vessel.ID},
	}
	overview, err := svc.EngineOverview(ctx, actor, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(overview.Equipment) != 15 {
		t.Fatalf("equipment count = %d want 15", len(overview.Equipment))
	}
	if overview.Equipment[0].Label != "Main Engine (PORT)" {
		t.Fatalf("first equipment = %s", overview.Equipment[0].Label)
	}
	if overview.Equipment[6].IsActive {
		t.Fatal("Aux Engine No.3 should be inactive")
	}
	var dailyTask *pms.EngineTaskDTO
	for i := range overview.Equipment[0].Tasks {
		task := &overview.Equipment[0].Tasks[i]
		if task.IntervalKind == "DAILY" {
			dailyTask = task
			break
		}
	}
	if dailyTask == nil {
		t.Fatal("daily Main Engine task not found")
	}
	updated, err := svc.CompleteEngineTask(ctx, actor, pms.CompleteEngineTaskInput{
		VesselEquipmentID: overview.Equipment[0].ID,
		TaskTemplateID:    dailyTask.ID,
		DoneOn:            time.Now().In(mustWIB()).Format("2006-01-02"),
		Note:              "Pemeriksaan dummy",
	})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, task := range updated.Equipment[0].Tasks {
		if task.ID == dailyTask.ID && task.Status == "SELESAI" {
			found = true
		}
	}
	if !found {
		t.Fatal("completed daily task did not become SELESAI")
	}
	_, err = svc.CompleteEngineTask(ctx, actor, pms.CompleteEngineTaskInput{
		VesselEquipmentID: overview.Equipment[0].ID,
		TaskTemplateID:    dailyTask.ID,
		DoneOn:            time.Now().In(mustWIB()).Format("2006-01-02"),
	})
	if !errors.Is(err, pms.ErrValidation) {
		t.Fatalf("duplicate execution error = %v, want validation", err)
	}
	var hourlyTask *pms.EngineTaskDTO
	for i := range overview.Equipment[0].Tasks {
		task := &overview.Equipment[0].Tasks[i]
		if task.IntervalKind == "HOURS" {
			hourlyTask = task
			break
		}
	}
	if hourlyTask == nil {
		t.Fatal("hourly Main Engine task not found")
	}
	_, err = svc.CompleteEngineTask(ctx, actor, pms.CompleteEngineTaskInput{
		VesselEquipmentID: overview.Equipment[0].ID,
		TaskTemplateID:    hourlyTask.ID,
		DoneOn:            time.Now().In(mustWIB()).Format("2006-01-02"),
	})
	if !errors.Is(err, pms.ErrValidation) {
		t.Fatalf("missing RH error = %v, want validation", err)
	}
	otherActor := actor
	otherActor.VesselIDs = nil
	_, err = svc.CompleteEngineTask(ctx, otherActor, pms.CompleteEngineTaskInput{
		VesselEquipmentID: overview.Equipment[0].ID,
		TaskTemplateID:    dailyTask.ID,
		DoneOn:            time.Now().In(mustWIB()).Format("2006-01-02"),
	})
	if !errors.Is(err, pms.ErrForbidden) {
		t.Fatalf("other vessel error = %v, want forbidden", err)
	}
	var auditCount int
	if err := conn.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM audit_log
		WHERE actor_label = $1 AND action = 'pms_execution.create'
	`, username).Scan(&auditCount); err != nil {
		t.Fatal(err)
	}
	if auditCount < 1 {
		t.Fatalf("execution audit count = %d want at least 1", auditCount)
	}
}
