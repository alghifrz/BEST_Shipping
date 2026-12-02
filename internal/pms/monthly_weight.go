package pms

import (
	"math"
	"time"

	"github.com/diuk-solution/best-fleet/internal/pms/due"
)

func daysInCalendarMonth(year, month int) int {
	if month < 1 || month > 12 {
		return 30
	}
	return time.Date(year, time.Month(month+1), 0, 0, 0, 0, 0, time.UTC).Day()
}

// TaskMonthlyWeight returns planned workload units for one task in a calendar month (WIB).
func TaskMonthlyWeight(intervalKind string, intervalValue *int, year, month int) int {
	days := daysInCalendarMonth(year, month)
	kind := intervalKind
	var v int
	if intervalValue != nil {
		v = *intervalValue
	}
	switch kind {
	case due.KindDaily:
		return days
	case due.KindWeekly:
		return int(math.Ceil(float64(days) / 7))
	case due.KindMonthly:
		return 1
	case due.KindWeeks:
		if v <= 0 {
			return 0
		}
		return int(math.Ceil(float64(days) / float64(7*v)))
	case due.KindMonths:
		if v <= 0 {
			return 0
		}
		w := math.Ceil(float64(days) / float64(30*v))
		if w < 1 {
			return 1
		}
		return int(w)
	case due.KindHours:
		return 1
	default:
		return 1
	}
}
