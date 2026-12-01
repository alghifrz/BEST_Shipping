package pms

import (
	"fmt"
	"time"

	"github.com/diuk-solution/best-fleet/internal/pms/due"
)

const maxTrackingDays = 93

type PMSTrackingDayCell struct {
	Date string `json:"date"`
	Done bool   `json:"done"`
	Due  bool   `json:"due"`
}

type taskExecHistory struct {
	dates []time.Time
	rh    map[string]float64 // YYYY-MM-DD -> rh_at_done
}

func taskExecKey(vesselEquipmentID, taskTemplateID string) string {
	return vesselEquipmentID + "\x00" + taskTemplateID
}

func indexExecutionsByTask(rows []ListPMSExecutionsByVesselRow) map[string]*taskExecHistory {
	out := make(map[string]*taskExecHistory)
	loc := wib()
	for _, row := range rows {
		key := taskExecKey(row.VesselEquipmentID, row.TaskTemplateID)
		h := out[key]
		if h == nil {
			h = &taskExecHistory{rh: make(map[string]float64)}
			out[key] = h
		}
		done := row.DoneOn.In(loc)
		h.dates = append(h.dates, done)
		if row.RhAtDone.Valid {
			var v float64
			if _, err := fmt.Sscanf(row.RhAtDone.String, "%f", &v); err == nil {
				h.rh[done.Format("2006-01-02")] = v
			}
		}
	}
	return out
}

func dateRangeDays(from, to time.Time) ([]time.Time, error) {
	loc := wib()
	from = time.Date(from.Year(), from.Month(), from.Day(), 0, 0, 0, 0, loc)
	to = time.Date(to.Year(), to.Month(), to.Day(), 0, 0, 0, 0, loc)
	if to.Before(from) {
		return nil, fmt.Errorf("%w: rentang tanggal tidak valid", ErrValidation)
	}
	days := make([]time.Time, 0, 32)
	for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
		days = append(days, d)
	}
	if len(days) > maxTrackingDays {
		return nil, fmt.Errorf("%w: rentang maksimal %d hari", ErrValidation, maxTrackingDays)
	}
	return days, nil
}

func sameCalendarDay(a, b time.Time) bool {
	loc := wib()
	af := a.In(loc).Format("2006-01-02")
	bf := b.In(loc).Format("2006-01-02")
	return af == bf
}

func lastExecutionOnOrBefore(execs []time.Time, day time.Time) (*time.Time, *float64) {
	loc := wib()
	day = time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, loc)
	var last *time.Time
	for _, e := range execs {
		e = e.In(loc)
		ed := time.Date(e.Year(), e.Month(), e.Day(), 0, 0, 0, 0, loc)
		if ed.After(day) {
			continue
		}
		if last == nil || ed.After(*last) {
			t := ed
			last = &t
		}
	}
	return last, nil
}

func rhAtDoneOn(execs []time.Time, rh map[string]float64, lastDone *time.Time) *float64 {
	if lastDone == nil {
		return nil
	}
	if v, ok := rh[lastDone.Format("2006-01-02")]; ok {
		return &v
	}
	return nil
}

func buildDayCells(
	days []time.Time,
	h *taskExecHistory,
	intervalKind string,
	intervalValue *int,
	_ *float64,
) []PMSTrackingDayCell {
	if h == nil {
		h = &taskExecHistory{rh: map[string]float64{}}
	}
	loc := wib()
	cells := make([]PMSTrackingDayCell, 0, len(days))
	for _, day := range days {
		done := false
		for _, e := range h.dates {
			if sameCalendarDay(e, day) {
				done = true
				break
			}
		}
		cell := PMSTrackingDayCell{
			Date: day.Format("2006-01-02"),
			Done: done,
		}
		if !done {
			lastDone, _ := lastExecutionOnOrBefore(h.dates, day)
			if lastDone != nil {
				if nextDue := due.NextCalendarDueOn(*lastDone, intervalKind, intervalValue, loc); nextDue != nil {
					cell.Due = due.SameCalendarDay(day, *nextDue, loc)
				}
			}
		}
		cells = append(cells, cell)
	}
	return cells
}