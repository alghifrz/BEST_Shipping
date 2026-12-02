package pms

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/diuk-solution/best-fleet/internal/pms/due"
	"github.com/diuk-solution/best-fleet/internal/pms/seed"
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

func lastExecutionStrictlyBefore(execs []time.Time, day time.Time) *time.Time {
	loc := wib()
	day = time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, loc)
	var last *time.Time
	for _, e := range execs {
		e = e.In(loc)
		ed := time.Date(e.Year(), e.Month(), e.Day(), 0, 0, 0, 0, loc)
		if !ed.Before(day) {
			continue
		}
		if last == nil || ed.After(*last) {
			t := ed
			last = &t
		}
	}
	return last
}

func lastRHAtExecution(h *taskExecHistory, lastDone *time.Time) *float64 {
	if h == nil || lastDone == nil {
		return nil
	}
	if v, ok := h.rh[lastDone.Format("2006-01-02")]; ok {
		f := v
		return &f
	}
	return nil
}

func calendarCheckDue(day, rangeStart time.Time, lastDone *time.Time, kind string, intervalValue *int, loc *time.Location) bool {
	switch kind {
	case due.KindDaily:
		return true
	case due.KindWeekly, due.KindWeeks, due.KindMonthly, due.KindMonths:
		var anchor time.Time
		if lastDone != nil {
			anchor = *lastDone
		} else {
			anchor = rangeStart.AddDate(0, 0, -1)
		}
		next := due.NextCalendarDueOn(anchor, kind, intervalValue, loc)
		if next == nil {
			return false
		}
		d := dateOnly(day, loc)
		nd := dateOnly(*next, loc)
		return !d.Before(nd)
	default:
		return false
	}
}

func hoursCheckDue(
	day time.Time,
	h *taskExecHistory,
	execs []time.Time,
	intervalValue *int,
	rhSnapshots []VesselRHDaySnapshot,
	columnDays []string,
	typeCode string,
	position *string,
	loc *time.Location,
) bool {
	if intervalValue == nil || *intervalValue <= 0 {
		return false
	}
	pick := rhPickerForEquipment(typeCode, position)
	if pick == nil {
		return false
	}
	lastDone := lastExecutionStrictlyBefore(execs, day)
	lastRH := lastRHAtExecution(h, lastDone)
	currentRH := rhAtOrBeforeDay(rhSnapshots, columnDays, day.Format("2006-01-02"), pick)
	st := due.Evaluate(due.Input{
		IntervalKind:  due.KindHours,
		IntervalValue: intervalValue,
		Now:           day,
		Location:      loc,
		LastDoneOn:    lastDone,
		LastRHAtDone:  lastRH,
		CurrentRH:     currentRH,
	})
	switch st {
	case due.StatusBelum, due.StatusSegera, due.StatusLewat, due.StatusRHBelumAda, due.StatusBelumAdaBaseline:
		return true
	default:
		return false
	}
}

func dateOnly(t time.Time, loc *time.Location) time.Time {
	if loc == nil {
		loc = wib()
	}
	t = t.In(loc)
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, loc)
}

func buildDayCells(
	days []time.Time,
	rangeStart time.Time,
	h *taskExecHistory,
	intervalKind string,
	intervalValue *int,
	rhSnapshots []VesselRHDaySnapshot,
	columnDays []string,
	equipmentTypeCode string,
	equipmentPosition *string,
) []PMSTrackingDayCell {
	if h == nil {
		h = &taskExecHistory{rh: map[string]float64{}}
	}
	loc := wib()
	rangeStart = dateOnly(rangeStart, loc)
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
			switch intervalKind {
			case due.KindHours:
				cell.Due = hoursCheckDue(day, h, h.dates, intervalValue, rhSnapshots, columnDays, equipmentTypeCode, equipmentPosition, loc)
			default:
				lastDone := lastExecutionStrictlyBefore(h.dates, day)
				cell.Due = calendarCheckDue(day, rangeStart, lastDone, intervalKind, intervalValue, loc)
			}
		}
		cells = append(cells, cell)
	}
	return cells
}

// rhPickerForEquipment maps vessel_equipment to Daily Report RH columns.
// Gear Box PORT/STARBOARD uses Main Engine PORT/STARBOARD RH (rh_me_p / rh_me_s); Aux uses rh_ae_1..3.
func rhPickerForEquipment(typeCode string, position *string) func(VesselRHDaySnapshot) *string {
	pos := ""
	if position != nil {
		pos = strings.ToUpper(strings.TrimSpace(*position))
	}
	code := strings.ToUpper(strings.TrimSpace(typeCode))
	switch code {
	case seed.TypeMainEngine, seed.TypeGearBox:
		switch pos {
		case "PORT":
			return func(s VesselRHDaySnapshot) *string { return s.RhMeP }
		case "STARBOARD":
			return func(s VesselRHDaySnapshot) *string { return s.RhMeS }
		}
	case seed.TypeAuxEngine:
		switch pos {
		case "NO_1":
			return func(s VesselRHDaySnapshot) *string { return s.RhAe1 }
		case "NO_2":
			return func(s VesselRHDaySnapshot) *string { return s.RhAe2 }
		case "NO_3":
			return func(s VesselRHDaySnapshot) *string { return s.RhAe3 }
		}
	}
	return nil
}

func rhAtOrBeforeDay(snapshots []VesselRHDaySnapshot, columnDays []string, day string, pick func(VesselRHDaySnapshot) *string) *float64 {
	if pick == nil {
		return nil
	}
	byDate := make(map[string]VesselRHDaySnapshot, len(snapshots))
	for _, s := range snapshots {
		byDate[s.Date] = s
	}
	var last *float64
	for _, d := range columnDays {
		if d > day {
			break
		}
		snap, ok := byDate[d]
		if !ok {
			continue
		}
		if raw := pick(snap); raw != nil {
			if f, ok := parseRHString(*raw); ok {
				last = &f
			}
		}
	}
	return last
}

func parseRHString(s string) (float64, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, false
	}
	s = strings.ReplaceAll(s, ",", ".")
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, false
	}
	return v, true
}
