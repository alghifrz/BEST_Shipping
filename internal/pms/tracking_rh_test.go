package pms

import "testing"

func TestBuildRHTrackingRows(t *testing.T) {
	days := []string{"2026-12-01", "2026-12-02"}
	meP := "7147"
	snapshots := []VesselRHDaySnapshot{
		{Date: "2026-12-01", RhMeP: &meP},
		{Date: "2026-12-02", RhMeP: nil, RhMeS: ptrStr("8613")},
	}
	rows := buildRHTrackingRows(days, snapshots)
	if len(rows) != 5 {
		t.Fatalf("expected 5 machines, got %d", len(rows))
	}
	if rows[0].Label != "M/E (P)" || rows[0].Days[0].Value == nil || *rows[0].Days[0].Value != "7147" {
		t.Fatalf("M/E (P) day1: %+v", rows[0].Days[0])
	}
	if rows[0].Days[1].Value != nil {
		t.Fatalf("M/E (P) day2 should be empty, got %v", *rows[0].Days[1].Value)
	}
	if rows[1].Days[1].Value == nil || *rows[1].Days[1].Value != "8613" {
		t.Fatalf("M/E (S) day2: %+v", rows[1].Days[1])
	}
}

func ptrStr(s string) *string { return &s }
