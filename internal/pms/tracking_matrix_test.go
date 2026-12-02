package pms

import (
	"testing"
	"time"
)

func TestDateRangeDaysCapsAtMax(t *testing.T) {
	loc := wib()
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, loc)
	to := from.AddDate(0, 0, maxTrackingDays-1)
	_, err := dateRangeDays(from, to)
	if err != nil {
		t.Fatalf("exact max should pass: %v", err)
	}
	to = from.AddDate(0, 0, maxTrackingDays)
	if _, err := dateRangeDays(from, to); err == nil {
		t.Fatal("expected error over max days")
	}
}

func TestBuildDayCellsDoneOverridesDue(t *testing.T) {
	loc := wib()
	day := time.Date(2026, 3, 15, 0, 0, 0, 0, loc)
	h := &taskExecHistory{
		dates: []time.Time{day},
		rh:    map[string]float64{},
	}
	cells := buildDayCells([]time.Time{day}, day, h, "WEEKLY", nil, nil, nil, "", nil)
	if len(cells) != 1 {
		t.Fatalf("expected 1 cell, got %d", len(cells))
	}
	if !cells[0].Done || cells[0].Due {
		t.Fatalf("done day should not be due: %+v", cells[0])
	}
}

func TestBuildDayCellsDailyMarksAllDue(t *testing.T) {
	loc := wib()
	d1 := time.Date(2026, 3, 1, 0, 0, 0, 0, loc)
	d2 := time.Date(2026, 3, 2, 0, 0, 0, 0, loc)
	h := &taskExecHistory{dates: nil, rh: map[string]float64{}}
	cells := buildDayCells([]time.Time{d1, d2}, d1, h, "DAILY", nil, nil, nil, "", nil)
	if len(cells) != 2 || !cells[0].Due || !cells[1].Due {
		t.Fatalf("daily empty cells should be due: %+v", cells)
	}
}

func TestRhPickerGearBoxUsesMainEngineRH(t *testing.T) {
	meP := "100"
	meS := "200"
	snap := VesselRHDaySnapshot{RhMeP: &meP, RhMeS: &meS}
	port := "PORT"
	stbd := "STARBOARD"
	if v := rhPickerForEquipment("GEAR_BOX", &port)(snap); v == nil || *v != "100" {
		t.Fatalf("gear box PORT: %v", v)
	}
	if v := rhPickerForEquipment("GEAR_BOX", &stbd)(snap); v == nil || *v != "200" {
		t.Fatalf("gear box STBD: %v", v)
	}
}

func TestBuildDayCellsWeeklyDueAndOverdue(t *testing.T) {
	loc := wib()
	rangeStart := time.Date(2026, 3, 1, 0, 0, 0, 0, loc)
	lastDone := time.Date(2026, 3, 1, 0, 0, 0, 0, loc)
	dueDay := time.Date(2026, 3, 8, 0, 0, 0, 0, loc)
	overdue := time.Date(2026, 3, 10, 0, 0, 0, 0, loc)
	h := &taskExecHistory{
		dates: []time.Time{lastDone},
		rh:    map[string]float64{},
	}
	cells := buildDayCells([]time.Time{dueDay, overdue}, rangeStart, h, "WEEKLY", nil, nil, nil, "", nil)
	if len(cells) != 2 {
		t.Fatalf("expected 2 cells, got %d", len(cells))
	}
	if !cells[0].Due || cells[0].Done {
		t.Fatalf("due day: %+v", cells[0])
	}
	if !cells[1].Due || cells[1].Done {
		t.Fatalf("overdue day should stay due until done: %+v", cells[1])
	}
}
