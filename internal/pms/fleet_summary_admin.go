package pms

import (
	"context"
	"fmt"
	"time"

	"github.com/diuk-solution/best-fleet/internal/auth"
)

type DeptMonthlyComplianceDTO struct {
	Plan    int `json:"plan"`
	Done    int `json:"done"`
	Percent int `json:"percent"`
}

type VesselMonthlyComplianceDTO struct {
	VesselID   string                   `json:"vessel_id"`
	VesselName string                   `json:"vessel_name"`
	Engine     DeptMonthlyComplianceDTO `json:"engine"`
	Deck       DeptMonthlyComplianceDTO `json:"deck"`
}

type FleetMonthlySummaryDTO struct {
	Year  int                          `json:"year"`
	Month int                          `json:"month"`
	Items []VesselMonthlyComplianceDTO `json:"items"`
}

func (s *Service) FleetMonthlySummaryAdmin(ctx context.Context, actor auth.Principal, year, month int) (*FleetMonthlySummaryDTO, error) {
	if err := s.requireAdmin(actor); err != nil {
		return nil, err
	}
	if year < 2000 || year > 2100 {
		return nil, fmt.Errorf("%w: tahun tidak valid", ErrValidation)
	}
	if month < 1 || month > 12 {
		return nil, fmt.Errorf("%w: bulan tidak valid", ErrValidation)
	}

	loc := wib()
	from := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, loc)
	lastDay := daysInCalendarMonth(year, month)
	to := time.Date(year, time.Month(month), lastDay, 0, 0, 0, 0, loc)

	q, err := s.q(s.db)
	if err != nil {
		return nil, err
	}
	vessels, err := q.ListActiveVesselsForPMS(ctx)
	if err != nil {
		return nil, err
	}

	out := &FleetMonthlySummaryDTO{Year: year, Month: month, Items: make([]VesselMonthlyComplianceDTO, 0, len(vessels))}

	for _, vessel := range vessels {
		execRows, err := q.ListPMSExecutionsInRange(ctx, ListPMSExecutionsInRangeParams{
			VesselID: vessel.ID, FromDate: from, ToDate: to,
		})
		if err != nil {
			return nil, err
		}
		execCount := make(map[string]int, len(execRows))
		for _, ex := range execRows {
			key := taskExecKey(ex.VesselEquipmentID, ex.TaskTemplateID)
			execCount[key]++
		}

		item := VesselMonthlyComplianceDTO{
			VesselID: vessel.ID, VesselName: vessel.Name,
		}

		if engine, err := s.EngineOverview(ctx, actor, vessel.ID); err != nil {
			return nil, fmt.Errorf("engine overview %s: %w", vessel.Name, err)
		} else {
			item.Engine = complianceForTasks(engineTasks(engine), execCount, year, month)
		}

		if deck, err := s.DeckOverview(ctx, actor, vessel.ID); err != nil {
			return nil, fmt.Errorf("deck overview %s: %w", vessel.Name, err)
		} else {
			item.Deck = complianceForTasks(deckTasks(deck), execCount, year, month)
		}

		out.Items = append(out.Items, item)
	}
	return out, nil
}

type taskWeightInput struct {
	VesselEquipmentID string
	TaskID            string
	IntervalKind      string
	IntervalValue     *int
}

func engineTasks(overview EngineOverviewDTO) []taskWeightInput {
	var tasks []taskWeightInput
	for _, eq := range overview.Equipment {
		if !eq.IsActive {
			continue
		}
		for _, t := range eq.Tasks {
			tasks = append(tasks, taskWeightInput{
				VesselEquipmentID: eq.ID,
				TaskID:            t.ID,
				IntervalKind:      t.IntervalKind,
				IntervalValue:     t.IntervalValue,
			})
		}
	}
	return tasks
}

func deckTasks(overview DeckOverviewDTO) []taskWeightInput {
	var tasks []taskWeightInput
	for _, cat := range overview.Categories {
		for _, t := range cat.Tasks {
			tasks = append(tasks, taskWeightInput{
				VesselEquipmentID: cat.ID,
				TaskID:            t.ID,
				IntervalKind:      t.IntervalKind,
				IntervalValue:     t.IntervalValue,
			})
		}
	}
	return tasks
}

func complianceForTasks(tasks []taskWeightInput, execCount map[string]int, year, month int) DeptMonthlyComplianceDTO {
	plan := 0
	done := 0
	for _, t := range tasks {
		w := TaskMonthlyWeight(t.IntervalKind, t.IntervalValue, year, month)
		if w <= 0 {
			continue
		}
		plan += w
		n := execCount[taskExecKey(t.VesselEquipmentID, t.TaskID)]
		if n > w {
			n = w
		}
		done += n
	}
	pct := 0
	if plan > 0 {
		pct = int((int64(done) * 100) / int64(plan))
	}
	return DeptMonthlyComplianceDTO{Plan: plan, Done: done, Percent: pct}
}
