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
	cells := buildDayCells([]time.Time{day}, h, "WEEKLY", nil, nil)
	if len(cells) != 1 {
		t.Fatalf("expected 1 cell, got %d", len(cells))
	}
	if !cells[0].Done || cells[0].Due {
		t.Fatalf("done day should not be due: %+v", cells[0])
	}
}

func TestBuildDayCellsDueOnlyOnDueDate(t *testing.T) {
	loc := wib()
	lastDone := time.Date(2026, 3, 1, 0, 0, 0, 0, loc)
	dueDay := time.Date(2026, 3, 8, 0, 0, 0, 0, loc)
	overdue := time.Date(2026, 3, 10, 0, 0, 0, 0, loc)
	h := &taskExecHistory{
		dates: []time.Time{lastDone},
		rh:    map[string]float64{},
	}
	cells := buildDayCells([]time.Time{dueDay, overdue}, h, "WEEKLY", nil, nil)
	if len(cells) != 2 {
		t.Fatalf("expected 2 cells, got %d", len(cells))
	}
	if !cells[0].Due || cells[0].Done {
		t.Fatalf("due day: %+v", cells[0])
	}
	if cells[1].Due {
		t.Fatalf("overdue day should not be marked due: %+v", cells[1])
	}
}
