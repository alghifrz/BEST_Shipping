// Package due computes PMS Engine due status on read (no DB, no side effects).
package due

import (
	"time"
)

// TODO(Q-17): "SEGERA" threshold as fraction of interval remaining.
const SegeraThresholdFraction = 0.10

// Interval kinds stored on pms_task_templates.
const (
	KindDaily   = "DAILY"
	KindWeekly  = "WEEKLY"
	KindWeeks   = "WEEKS"
	KindMonthly = "MONTHLY"
	KindMonths  = "MONTHS"
	KindHours   = "HOURS"
)

// Status values for Engine tasks.
const (
	StatusSelesai          = "SELESAI"
	StatusBelum            = "BELUM"
	StatusSegera           = "SEGERA"
	StatusLewat            = "LEWAT"
	StatusRHBelumAda       = "RH_BELUM_ADA"
	StatusBelumAdaBaseline = "BELUM_ADA_BASELINE"
)

// Input is everything needed to evaluate one non-advisory task.
type Input struct {
	IntervalKind  string
	IntervalValue *int // nil for DAILY/WEEKLY/MONTHLY; set for MONTHS/HOURS
	Now           time.Time
	Location      *time.Location // Asia/Jakarta

	// LastDoneOn is the date (WIB calendar) of the latest active execution, if any.
	LastDoneOn *time.Time
	// LastRHAtDone is rh_at_done from that execution (HOURS only).
	LastRHAtDone *float64
	// CurrentRH is the latest RH from the equipment's RH source (HOURS only).
	CurrentRH *float64
	// HasCurrentRHFalse means the RH column was empty / missing.
	// Prefer CurrentRH == nil for missing; kept for clarity in callers.
}

// Evaluate returns due status. Advisory tasks must not be passed here.
func Evaluate(in Input) string {
	loc := in.Location
	if loc == nil {
		loc = time.UTC
	}
	now := in.Now.In(loc)

	switch in.IntervalKind {
	case KindDaily:
		return evalDaily(now, in.LastDoneOn, loc)
	case KindWeekly:
		return evalWeekly(now, in.LastDoneOn, loc)
	case KindWeeks:
		return evalWeeks(now, in.LastDoneOn, in.IntervalValue, loc)
	case KindMonthly:
		return evalMonthly(now, in.LastDoneOn, loc)
	case KindMonths:
		return evalMonths(now, in.LastDoneOn, in.IntervalValue, loc)
	case KindHours:
		return evalHours(in.LastRHAtDone, in.CurrentRH, in.IntervalValue)
	default:
		return StatusBelum
	}
}

func evalWeeks(now time.Time, lastDone *time.Time, intervalValue *int, loc *time.Location) string {
	if intervalValue == nil || *intervalValue <= 0 {
		return StatusBelum
	}
	if lastDone == nil {
		return StatusBelum
	}
	return evalRollingDate(now, lastDone.In(loc).AddDate(0, 0, *intervalValue*7), loc)
}

func evalDaily(now time.Time, lastDone *time.Time, loc *time.Location) string {
	if lastDone == nil {
		return StatusBelum
	}
	return evalRollingDate(now, lastDone.In(loc).AddDate(0, 0, 1), loc)
}

func evalWeekly(now time.Time, lastDone *time.Time, loc *time.Location) string {
	if lastDone == nil {
		return StatusBelum
	}
	return evalRollingDate(now, lastDone.In(loc).AddDate(0, 0, 7), loc)
}

func evalMonthly(now time.Time, lastDone *time.Time, loc *time.Location) string {
	if lastDone == nil {
		return StatusBelum
	}
	return evalRollingDate(now, lastDone.In(loc).AddDate(0, 1, 0), loc)
}

// TODO(Q-18): rolling MONTHS from last done + n months.
func evalMonths(now time.Time, lastDone *time.Time, intervalValue *int, loc *time.Location) string {
	if intervalValue == nil || *intervalValue <= 0 {
		return StatusBelum
	}
	// TODO(Q-19): no execution and no baseline → BELUM_ADA_BASELINE, not LEWAT.
	if lastDone == nil {
		return StatusBelumAdaBaseline
	}
	n := *intervalValue
	dueDate := lastDone.In(loc).AddDate(0, n, 0)
	dueDate = dateOnly(dueDate, loc)
	today := dateOnly(now, loc)

	if today.After(dueDate) {
		return StatusLewat
	}
	if sameDate(today, dueDate) {
		return StatusBelum
	}

	// Remaining calendar days until due (exclusive of today count toward remaining).
	remaining := dueDate.Sub(today).Hours() / 24
	totalDays := float64(approxMonthDays(n))
	if totalDays <= 0 {
		return StatusBelum
	}
	if remaining/totalDays <= SegeraThresholdFraction {
		return StatusSegera
	}
	return StatusSelesai
}

func evalHours(lastRH, currentRH *float64, intervalValue *int) string {
	if intervalValue == nil || *intervalValue <= 0 {
		return StatusBelum
	}
	h := float64(*intervalValue)

	// TODO(Q-19): no baseline RH at done → BELUM_ADA_BASELINE (not LEWAT).
	if lastRH == nil {
		return StatusBelumAdaBaseline
	}
	if currentRH == nil {
		return StatusRHBelumAda
	}

	// Odd data (current RH below last service RH): treat as LEWAT, never panic.
	if *currentRH < *lastRH {
		return StatusLewat
	}

	nextDue := *lastRH + h
	remaining := nextDue - *currentRH
	if remaining < 0 {
		return StatusLewat
	}
	if remaining == 0 {
		return StatusBelum
	}
	if remaining/h <= SegeraThresholdFraction {
		return StatusSegera
	}
	return StatusSelesai
}

func evalRollingDate(now, dueDate time.Time, loc *time.Location) string {
	today := dateOnly(now, loc)
	dueDay := dateOnly(dueDate, loc)
	if today.Before(dueDay) {
		return StatusSelesai
	}
	if sameDate(today, dueDay) {
		return StatusBelum
	}
	return StatusLewat
}

func sameDate(a, b time.Time) bool {
	return a.Year() == b.Year() && a.YearDay() == b.YearDay()
}

func dateOnly(t time.Time, loc *time.Location) time.Time {
	t = t.In(loc)
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, loc)
}

func approxMonthDays(n int) int {
	// Approximate month length for SEGERA fraction; not calendar-exact.
	return n * 30
}

// NextCalendarDueOn is the next due calendar date after lastDone (WIB date).
// Returns nil for HOURS, unknown kinds, or invalid interval value.
func NextCalendarDueOn(lastDone time.Time, intervalKind string, intervalValue *int, loc *time.Location) *time.Time {
	if loc == nil {
		loc = time.UTC
	}
	last := dateOnly(lastDone.In(loc), loc)
	var next time.Time
	switch intervalKind {
	case KindDaily:
		next = last.AddDate(0, 0, 1)
	case KindWeekly:
		next = last.AddDate(0, 0, 7)
	case KindWeeks:
		if intervalValue == nil || *intervalValue <= 0 {
			return nil
		}
		next = last.AddDate(0, 0, *intervalValue*7)
	case KindMonthly:
		next = last.AddDate(0, 1, 0)
	case KindMonths:
		if intervalValue == nil || *intervalValue <= 0 {
			return nil
		}
		next = last.AddDate(0, *intervalValue, 0)
		next = dateOnly(next, loc)
	default:
		return nil
	}
	return &next
}

// SameCalendarDay reports whether a and b fall on the same local calendar day in loc.
func SameCalendarDay(a, b time.Time, loc *time.Location) bool {
	if loc == nil {
		loc = time.UTC
	}
	return sameDate(dateOnly(a.In(loc), loc), dateOnly(b.In(loc), loc))
}
