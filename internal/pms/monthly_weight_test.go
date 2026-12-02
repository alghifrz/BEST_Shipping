package pms

import "testing"

func TestTaskMonthlyWeight(t *testing.T) {
	if got := TaskMonthlyWeight("DAILY", nil, 2026, 12); got != 31 {
		t.Fatalf("DAILY Dec: got %d want 31", got)
	}
	if got := TaskMonthlyWeight("WEEKLY", nil, 2026, 12); got != 5 {
		t.Fatalf("WEEKLY Dec: got %d want 5", got)
	}
}

func TestComplianceForTasks(t *testing.T) {
	tasks := []taskWeightInput{{
		VesselEquipmentID: "ve1",
		TaskID:            "t1",
		IntervalKind:      "DAILY",
	}}
	exec := map[string]int{taskExecKey("ve1", "t1"): 15}
	c := complianceForTasks(tasks, exec, 2026, 12)
	if c.Plan != 31 || c.Done != 15 || c.Percent != 48 {
		t.Fatalf("compliance: %+v", c)
	}
}
