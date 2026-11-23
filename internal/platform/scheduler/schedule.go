package scheduler

import "time"

// Schedule computes the next run time after a given instant.
type Schedule interface {
	Next(after time.Time) time.Time
}

type monthlyAt struct {
	day, hour, minute int
	loc               *time.Location
}

// MonthlyAt schedules a job at day/hour/minute in loc every month.
//
// Day values 29–31 are clamped to the last day of shorter months so the job
// still runs every month (e.g. day=31 in February 2025 → 28 Feb 08:00).
func MonthlyAt(day, hour, minute int, loc *time.Location) Schedule {
	if loc == nil {
		loc = time.UTC
	}
	if day < 1 {
		day = 1
	}
	if day > 31 {
		day = 31
	}
	return monthlyAt{day: day, hour: hour, minute: minute, loc: loc}
}

func (m monthlyAt) Next(after time.Time) time.Time {
	after = after.In(m.loc)
	candidate := m.atYearMonth(after.Year(), after.Month())
	if candidate.After(after) {
		return candidate
	}
	year, month := after.Year(), after.Month()+1
	if month > 12 {
		month = 1
		year++
	}
	return m.atYearMonth(year, month)
}

func (m monthlyAt) atYearMonth(year int, month time.Month) time.Time {
	day := m.day
	last := daysInMonth(year, month)
	if day > last {
		day = last
	}
	return time.Date(year, month, day, m.hour, m.minute, 0, 0, m.loc)
}

func daysInMonth(year int, month time.Month) int {
	// Day 0 of next month is the last day of this month.
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
}
