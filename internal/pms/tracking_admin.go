package pms

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/diuk-solution/best-fleet/internal/auth"
)

type PMSTrackingRowDTO struct {
	Department        string               `json:"department"`
	GroupLabel        string               `json:"group_label"`
	VesselEquipmentID string               `json:"vessel_equipment_id"`
	TaskTemplateID    string               `json:"task_template_id"`
	Title             string               `json:"title"`
	IntervalKind      string               `json:"interval_kind"`
	IntervalValue     *int                 `json:"interval_value"`
	LastDoneOn        *string              `json:"last_done_on"`
	NextDueOn         *string              `json:"next_due_on"`
	NextDueRH         *float64             `json:"next_due_rh"`
	Status            string               `json:"status"`
	DoneInRange       bool                 `json:"done_in_range"`
	Days              []PMSTrackingDayCell `json:"days"`
}

type VesselPMSTrackingDTO struct {
	VesselID   string                  `json:"vessel_id"`
	VesselName string                  `json:"vessel_name"`
	FromDate   string                  `json:"from_date"`
	ToDate     string                  `json:"to_date"`
	Department string                  `json:"department"`
	ColumnDays []string                `json:"column_days"`
	RHRows     []PMSTrackingRHRowDTO   `json:"rh_rows,omitempty"`
	Items      []PMSTrackingRowDTO     `json:"items"`
}

func parseWIBDate(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, fmt.Errorf("%w: tanggal wajib diisi", ErrValidation)
	}
	return time.ParseInLocation("2006-01-02", s, wib())
}

func (s *Service) VesselPMSTrackingAdmin(
	ctx context.Context,
	actor auth.Principal,
	vesselID, fromDate, toDate, department string,
) (*VesselPMSTrackingDTO, error) {
	if err := s.requireAdmin(actor); err != nil {
		return nil, err
	}
	vesselID = strings.TrimSpace(vesselID)
	if vesselID == "" {
		return nil, fmt.Errorf("%w: kapal wajib dipilih", ErrValidation)
	}
	dept := strings.ToLower(strings.TrimSpace(department))
	if dept == "" {
		dept = "all"
	}
	if dept != "all" && dept != DeptEngine && dept != DeptDeck {
		return nil, fmt.Errorf("%w: departemen tidak valid", ErrValidation)
	}

	var from time.Time
	var to time.Time
	now := time.Now().In(wib())
	if strings.TrimSpace(fromDate) == "" || strings.TrimSpace(toDate) == "" {
		to = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, wib())
		from = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, wib())
	} else {
		var err error
		from, err = parseWIBDate(fromDate)
		if err != nil {
			return nil, err
		}
		to, err = parseWIBDate(toDate)
		if err != nil {
			return nil, err
		}
	}
	if to.Before(from) {
		return nil, fmt.Errorf("%w: tanggal akhir harus setelah tanggal awal", ErrValidation)
	}

	q, err := s.q(s.db)
	if err != nil {
		return nil, err
	}
	vessel, err := q.GetVesselForPMS(ctx, vesselID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	dayList, err := dateRangeDays(from, to)
	if err != nil {
		return nil, err
	}
	columnDays := make([]string, len(dayList))
	for i, d := range dayList {
		columnDays[i] = d.Format("2006-01-02")
	}

	allExecs, err := q.ListPMSExecutionsByVessel(ctx, vesselID)
	if err != nil {
		return nil, err
	}
	execByTask := indexExecutionsByTask(allExecs)

	var rhSnapshots []VesselRHDaySnapshot
	if s.rhRange != nil {
		rhSnapshots, err = s.rhRange.ListVesselRHInRange(ctx, vesselID, from, to)
		if err != nil {
			return nil, fmt.Errorf("list daily report rh: %w", err)
		}
	}

	out := &VesselPMSTrackingDTO{
		VesselID:   vessel.ID,
		VesselName: vessel.Name,
		FromDate:   from.Format("2006-01-02"),
		ToDate:     to.Format("2006-01-02"),
		Department: dept,
		ColumnDays: columnDays,
		Items:      make([]PMSTrackingRowDTO, 0),
	}

	appendRow := func(
		department, groupLabel, vesselEquipmentID string,
		task EngineTaskDTO,
		equipmentTypeCode string,
		equipmentPosition *string,
	) {
		key := taskExecKey(vesselEquipmentID, task.ID)
		h := execByTask[key]
		cells := buildDayCells(
			dayList, from, h, task.IntervalKind, task.IntervalValue,
			rhSnapshots, columnDays, equipmentTypeCode, equipmentPosition,
		)
		doneInRange := false
		for _, c := range cells {
			if c.Done {
				doneInRange = true
				break
			}
		}
		out.Items = append(out.Items, PMSTrackingRowDTO{
			Department:        department,
			GroupLabel:        groupLabel,
			VesselEquipmentID: vesselEquipmentID,
			TaskTemplateID:    task.ID,
			Title:             task.Title,
			IntervalKind:      task.IntervalKind,
			IntervalValue:     task.IntervalValue,
			LastDoneOn:        task.LastDoneOn,
			NextDueOn:         task.NextDueOn,
			NextDueRH:         task.NextDueRH,
			Status:            task.Status,
			DoneInRange:       doneInRange,
			Days:              cells,
		})
	}

	appendEngine := func() error {
		if dept != "all" && dept != DeptEngine {
			return nil
		}
		overview, err := s.EngineOverview(ctx, actor, vesselID)
		if err != nil {
			return err
		}
		for _, eq := range overview.Equipment {
			if !eq.IsActive {
				continue
			}
			for _, task := range eq.Tasks {
				appendRow(DeptEngine, eq.Label, eq.ID, task, eq.TypeCode, eq.Position)
			}
		}
		return nil
	}
	appendDeck := func() error {
		if dept != "all" && dept != DeptDeck {
			return nil
		}
		overview, err := s.DeckOverview(ctx, actor, vesselID)
		if err != nil {
			return err
		}
		for _, cat := range overview.Categories {
			for _, task := range cat.Tasks {
				appendRow(DeptDeck, cat.Label, cat.ID, task, "", nil)
			}
		}
		return nil
	}

	if err := appendEngine(); err != nil {
		return nil, err
	}
	if err := appendDeck(); err != nil {
		return nil, err
	}

	if len(rhSnapshots) > 0 && (dept == "all" || dept == DeptEngine) {
		out.RHRows = buildRHTrackingRows(columnDays, rhSnapshots)
	}

	return out, nil
}
