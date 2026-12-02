package pms

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/diuk-solution/best-fleet/internal/audit"
	"github.com/diuk-solution/best-fleet/internal/auth"
	platformdb "github.com/diuk-solution/best-fleet/internal/platform/db"
	"github.com/diuk-solution/best-fleet/internal/pms/due"
	"github.com/diuk-solution/best-fleet/internal/pms/seed"
)

// SetCurrentRHReader injects the Daily Report RH reader (call from wiring).
func (s *Service) SetCurrentRHReader(r CurrentRHReader) {
	s.rh = r
}

// SetVesselRHInRangeReader injects Daily Report RH-by-date reader (call from wiring).
func (s *Service) SetVesselRHInRangeReader(r VesselRHInRangeReader) {
	s.rhRange = r
}

// SeedEngineTemplates upserts equipment types and templates without replacing template IDs.
func (s *Service) SeedEngineTemplates(ctx context.Context) error {
	return platformdb.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		q, err := s.q(tx)
		if err != nil {
			return err
		}
		typeIDs := map[string]string{}
		for code, name := range seed.EquipmentTypeNames {
			row, err := q.UpsertEquipmentType(ctx, UpsertEquipmentTypeParams{Code: code, Name: name})
			if err != nil {
				return fmt.Errorf("upsert equipment type %s: %w", code, err)
			}
			typeIDs[code] = row.ID
			_ = audit.Record(ctx, tx, audit.Entry{
				ActorLabel: "seed",
				Action:     "pms_equipment_type.upsert",
				EntityType: "pms_equipment_type",
				EntityID:   row.ID,
				NewValue:   mustJSON(map[string]any{"code": code, "name": name}),
				Source:     "seed",
			})
		}

		existingByType := make(map[string]map[int32]PmsTaskTemplate, len(typeIDs))
		for code, typeID := range typeIDs {
			rows, err := q.ListActiveEngineTaskTemplatesByType(ctx, typeID)
			if err != nil {
				return fmt.Errorf("list templates %s: %w", code, err)
			}
			byOrder := make(map[int32]PmsTaskTemplate, len(rows))
			for _, row := range rows {
				byOrder[row.SortOrder] = row
			}
			existingByType[code] = byOrder
		}

		for _, t := range seed.EngineTemplates {
			typeID, ok := typeIDs[t.EquipmentTypeCode]
			if !ok {
				return fmt.Errorf("unknown equipment type %s", t.EquipmentTypeCode)
			}
			var iv sql.NullInt32
			if t.IntervalValue != nil {
				iv = sql.NullInt32{Int32: int32(*t.IntervalValue), Valid: true}
			}
			action := "pms_task_template.update"
			entityID := ""
			existing, found := existingByType[t.EquipmentTypeCode][int32(t.SortOrder)]
			if found {
				_, err = tx.ExecContext(ctx, `
					UPDATE pms_task_templates
					SET title = $2, interval_kind = $3, interval_value = $4,
					    is_advisory = $5, is_active = true, updated_at = now()
					WHERE id = $1
				`, existing.ID, t.Title, t.IntervalKind, iv, t.IsAdvisory)
				if err != nil {
					return fmt.Errorf("update template: %w", err)
				}
				entityID = existing.ID
				delete(existingByType[t.EquipmentTypeCode], int32(t.SortOrder))
			} else {
				action = "pms_task_template.create"
				row, insertErr := q.InsertEngineTaskTemplate(ctx, InsertEngineTaskTemplateParams{
					EquipmentTypeID: typeID,
					Title:           t.Title,
					IntervalKind:    t.IntervalKind,
					IntervalValue:   iv,
					SortOrder:       int32(t.SortOrder),
					IsAdvisory:      t.IsAdvisory,
					IsActive:        true,
				})
				if insertErr != nil {
					return fmt.Errorf("insert template: %w", insertErr)
				}
				entityID = row.ID
			}
			_ = audit.Record(ctx, tx, audit.Entry{
				ActorLabel: "seed",
				Action:     action,
				EntityType: "pms_task_template",
				EntityID:   entityID,
				NewValue: mustJSON(map[string]any{
					"equipment_type": t.EquipmentTypeCode,
					"interval_kind":  t.IntervalKind,
					"is_advisory":    t.IsAdvisory,
					"sort_order":     t.SortOrder,
				}),
				Source: "seed",
			})
		}
		for _, staleByOrder := range existingByType {
			for _, stale := range staleByOrder {
				if _, err := tx.ExecContext(ctx, `
					UPDATE pms_task_templates
					SET is_active = false, updated_at = now()
					WHERE id = $1
				`, stale.ID); err != nil {
					return fmt.Errorf("deactivate stale template: %w", err)
				}
			}
		}
		return nil
	})
}

type vesselEquipSpec struct {
	TypeCode string
	Label    string
	Position sql.NullString
	Active   bool
	// LinkGBToMEPosition, if set on GEAR_BOX, wires rh_source to ME with that position.
	LinkGBToMEPosition string
}

// SeedVesselEquipment creates the 15 Engine equipment slots for a vessel when empty.
// ae3Active controls Aux Engine No.3 is_active.
func (s *Service) SeedVesselEquipment(ctx context.Context, vesselID string, ae3Active bool) error {
	return platformdb.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		q, err := s.q(tx)
		if err != nil {
			return err
		}
		if _, err := q.GetVesselForPMS(ctx, vesselID); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return fmt.Errorf("%w: kapal tidak ditemukan", ErrNotFound)
			}
			return err
		}
		n, err := q.CountVesselEquipment(ctx, vesselID)
		if err != nil {
			return err
		}
		if n > 0 {
			return nil
		}

		typeIDs := map[string]string{}
		types, err := q.ListEquipmentTypes(ctx)
		if err != nil {
			return err
		}
		for _, et := range types {
			typeIDs[et.Code] = et.ID
		}
		for _, code := range []string{
			seed.TypeMainEngine, seed.TypeGearBox, seed.TypeAuxEngine,
			seed.TypeSteeringGear, seed.TypePump, seed.TypeOWS, seed.TypeTank,
		} {
			if _, ok := typeIDs[code]; !ok {
				return fmt.Errorf("equipment type %s not seeded; call SeedEngineTemplates first", code)
			}
		}

		pos := func(p string) sql.NullString { return sql.NullString{String: p, Valid: true} }
		specs := []vesselEquipSpec{
			{seed.TypeMainEngine, "Main Engine (PORT)", pos("PORT"), true, ""},
			{seed.TypeMainEngine, "Main Engine (STARBOARD)", pos("STARBOARD"), true, ""},
			{seed.TypeGearBox, "Gear Box (PORT)", pos("PORT"), true, "PORT"},
			{seed.TypeGearBox, "Gear Box (STARBOARD)", pos("STARBOARD"), true, "STARBOARD"},
			{seed.TypeAuxEngine, "Aux Engine No.1", pos("NO_1"), true, ""},
			{seed.TypeAuxEngine, "Aux Engine No.2", pos("NO_2"), true, ""},
			{seed.TypeAuxEngine, "Aux Engine No.3", pos("NO_3"), ae3Active, ""},
			{seed.TypeSteeringGear, "Steering Gear", sql.NullString{}, true, ""},
			{seed.TypePump, "GS Pump", sql.NullString{}, true, ""},
			{seed.TypePump, "Fuel Transfer Pump", sql.NullString{}, true, ""},
			{seed.TypePump, "Fresh Transfer Pump", sql.NullString{}, true, ""},
			{seed.TypePump, "Purifier MDO", sql.NullString{}, true, ""},
			{seed.TypePump, "Winch Jangkar", sql.NullString{}, true, ""},
			{seed.TypeOWS, "Oli Water Separator", sql.NullString{}, true, ""},
			{seed.TypeTank, "Tanki", sql.NullString{}, true, ""},
		}

		meByPos := map[string]string{}
		var pendingGB []struct {
			id  string
			pos string
		}

		for _, sp := range specs {
			row, err := q.InsertVesselEquipment(ctx, InsertVesselEquipmentParams{
				VesselID:            vesselID,
				EquipmentTypeID:     typeIDs[sp.TypeCode],
				Label:               sp.Label,
				Position:            sp.Position,
				IsActive:            sp.Active,
				RhSourceEquipmentID: nil,
			})
			if err != nil {
				return fmt.Errorf("insert vessel equipment %s: %w", sp.Label, err)
			}
			_ = audit.Record(ctx, tx, audit.Entry{
				ActorLabel: "seed",
				Action:     "vessel_equipment.create",
				EntityType: "vessel_equipment",
				EntityID:   row.ID,
				NewValue: mustJSON(map[string]any{
					"vessel_id": vesselID,
					"label":     sp.Label,
					"is_active": sp.Active,
				}),
				Source: "seed",
			})
			if sp.TypeCode == seed.TypeMainEngine && sp.Position.Valid {
				meByPos[sp.Position.String] = row.ID
			}
			if sp.TypeCode == seed.TypeGearBox && sp.LinkGBToMEPosition != "" {
				pendingGB = append(pendingGB, struct {
					id  string
					pos string
				}{row.ID, sp.LinkGBToMEPosition})
			}
		}

		for _, gb := range pendingGB {
			meID, ok := meByPos[gb.pos]
			if !ok {
				return fmt.Errorf("missing ME for gear box position %s", gb.pos)
			}
			meIDCopy := meID
			if _, err := q.UpdateVesselEquipmentRHSource(ctx, UpdateVesselEquipmentRHSourceParams{
				ID:                  gb.id,
				RhSourceEquipmentID: &meIDCopy,
			}); err != nil {
				return err
			}
			_ = audit.Record(ctx, tx, audit.Entry{
				ActorLabel: "seed",
				Action:     "vessel_equipment.update_rh_source",
				EntityType: "vessel_equipment",
				EntityID:   gb.id,
				NewValue:   mustJSON(map[string]any{"rh_source_equipment_id": meID}),
				Source:     "seed",
			})
		}
		return nil
	})
}

// CountActiveEngineTasks returns non-advisory active task bindings for a vessel.
func (s *Service) CountActiveEngineTasks(ctx context.Context, vesselID string) (int, error) {
	q, err := s.q(s.db)
	if err != nil {
		return 0, err
	}
	n, err := q.CountActiveNonAdvisoryTasksForVessel(ctx, vesselID)
	return int(n), err
}

// EngineTemplateCounts returns task/advisory counts per equipment type code.
func (s *Service) EngineTemplateCounts(ctx context.Context) (map[string]struct{ Tasks, Advisory int }, error) {
	q, err := s.q(s.db)
	if err != nil {
		return nil, err
	}
	rows, err := q.CountActiveEngineTaskTemplatesByTypeCode(ctx)
	if err != nil {
		return nil, err
	}
	out := map[string]struct{ Tasks, Advisory int }{}
	for _, r := range rows {
		out[r.EquipmentTypeCode] = struct{ Tasks, Advisory int }{
			Tasks:    int(r.TaskCount),
			Advisory: int(r.AdvisoryCount),
		}
	}
	return out, nil
}

type RecordExecutionInput struct {
	VesselEquipmentID string
	TaskTemplateID    string
	DoneOn            time.Time // date in WIB
	RHAtDone          *float64
	Note              string
}

// RecordExecution appends an active execution and writes audit in the same transaction.
func (s *Service) RecordExecution(ctx context.Context, actor auth.Principal, in RecordExecutionInput) (string, error) {
	if in.VesselEquipmentID == "" || in.TaskTemplateID == "" {
		return "", fmt.Errorf("%w: peralatan dan template wajib", ErrValidation)
	}
	var id string
	err := platformdb.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		q, err := s.q(tx)
		if err != nil {
			return err
		}
		var rh sql.NullString
		if in.RHAtDone != nil {
			rh = sql.NullString{String: fmt.Sprintf("%.1f", *in.RHAtDone), Valid: true}
		}
		row, err := q.InsertPMSExecution(ctx, InsertPMSExecutionParams{
			VesselEquipmentID: in.VesselEquipmentID,
			TaskTemplateID:    in.TaskTemplateID,
			DoneOn:            dateOnlyWIB(in.DoneOn),
			RhAtDone:          rh,
			Note:              in.Note,
			DoneByUserID:      &actor.UserID,
		})
		if err != nil {
			return fmt.Errorf("insert execution: %w", err)
		}
		id = row.ID
		return audit.Record(ctx, tx, audit.Entry{
			ActorUserID: &actor.UserID,
			ActorLabel:  actor.Username,
			Action:      "pms_execution.create",
			EntityType:  "pms_execution",
			EntityID:    row.ID,
			NewValue: mustJSON(map[string]any{
				"vessel_equipment_id": in.VesselEquipmentID,
				"task_template_id":    in.TaskTemplateID,
				"done_on":             dateOnlyWIB(in.DoneOn).Format("2006-01-02"),
			}),
			Source: "api",
		})
	})
	return id, err
}

// VoidExecution soft-voids an execution (append-only correction path).
func (s *Service) VoidExecution(ctx context.Context, actor auth.Principal, executionID string) error {
	return platformdb.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		q, err := s.q(tx)
		if err != nil {
			return err
		}
		row, err := q.VoidPMSExecution(ctx, executionID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return fmt.Errorf("%w: eksekusi tidak ditemukan", ErrNotFound)
			}
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{
			ActorUserID: &actor.UserID,
			ActorLabel:  actor.Username,
			Action:      "pms_execution.void",
			EntityType:  "pms_execution",
			EntityID:    row.ID,
			Source:      "api",
		})
	})
}

type EngineTaskDTO struct {
	ID              string   `json:"id"`
	Title           string   `json:"title"`
	IntervalKind    string   `json:"interval_kind"`
	IntervalValue   *int     `json:"interval_value"`
	Status          string   `json:"status"`
	LastDoneOn      *string  `json:"last_done_on"`
	LastRHAtDone    *float64 `json:"last_rh_at_done"`
	CurrentRH       *float64 `json:"current_rh"`
	NextDueOn       *string  `json:"next_due_on"`
	NextDueRH       *float64 `json:"next_due_rh"`
	LastExecutionID *string  `json:"last_execution_id"`
}

type EngineEquipmentDTO struct {
	ID        string          `json:"id"`
	VesselID  string          `json:"vessel_id"`
	Label     string          `json:"label"`
	TypeCode  string          `json:"type_code"`
	Position  *string         `json:"position"`
	IsActive  bool            `json:"is_active"`
	SortOrder int             `json:"sort_order"`
	Tasks     []EngineTaskDTO `json:"tasks"`
}

type EngineOverviewDTO struct {
	VesselID   string               `json:"vessel_id"`
	VesselName string               `json:"vessel_name"`
	Equipment  []EngineEquipmentDTO `json:"equipment"`
}

func (s *Service) EngineOverview(ctx context.Context, actor auth.Principal, vesselID string) (EngineOverviewDTO, error) {
	if strings.TrimSpace(vesselID) == "" {
		if actor.Role != auth.RoleKKM || len(actor.VesselIDs) == 0 {
			return EngineOverviewDTO{}, fmt.Errorf("%w: kapal wajib dipilih", ErrValidation)
		}
		vesselID = actor.VesselIDs[0]
	}
	if actor.Role == auth.RoleKKM {
		if !contains(actor.VesselIDs, vesselID) {
			return EngineOverviewDTO{}, ErrForbidden
		}
	} else if actor.Role != auth.RoleAdmin {
		return EngineOverviewDTO{}, ErrForbidden
	}

	q, err := s.q(s.db)
	if err != nil {
		return EngineOverviewDTO{}, err
	}
	vessel, err := q.GetVesselForPMS(ctx, vesselID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return EngineOverviewDTO{}, ErrNotFound
		}
		return EngineOverviewDTO{}, err
	}
	equipment, err := q.ListVesselEquipment(ctx, vesselID)
	if err != nil {
		return EngineOverviewDTO{}, err
	}
	types, err := q.ListEquipmentTypes(ctx)
	if err != nil {
		return EngineOverviewDTO{}, err
	}
	typeCodes := make(map[string]string, len(types))
	for _, item := range types {
		typeCodes[item.ID] = item.Code
	}

	out := EngineOverviewDTO{
		VesselID: vessel.ID, VesselName: vessel.Name,
		Equipment: make([]EngineEquipmentDTO, 0, len(equipment)),
	}
	for _, item := range equipment {
		dto := EngineEquipmentDTO{
			ID: item.ID, VesselID: item.VesselID, Label: item.Label,
			TypeCode: typeCodes[item.EquipmentTypeID], IsActive: item.IsActive,
			SortOrder: engineEquipmentOrder(item.Label),
			Tasks:     make([]EngineTaskDTO, 0),
		}
		if item.Position.Valid {
			position := item.Position.String
			dto.Position = &position
		}
		if item.IsActive {
			templates, err := q.ListActiveEngineTaskTemplatesByType(ctx, item.EquipmentTypeID)
			if err != nil {
				return EngineOverviewDTO{}, err
			}
			currentRH, err := s.resolveCurrentRH(ctx, q, vesselID, item)
			if err != nil {
				return EngineOverviewDTO{}, err
			}
			for _, tmpl := range templates {
				if tmpl.IsAdvisory {
					continue
				}
				task, err := s.taskDTO(ctx, q, item, tmpl, currentRH)
				if err != nil {
					return EngineOverviewDTO{}, err
				}
				dto.Tasks = append(dto.Tasks, task)
			}
		}
		out.Equipment = append(out.Equipment, dto)
	}
	sort.SliceStable(out.Equipment, func(i, j int) bool {
		return out.Equipment[i].SortOrder < out.Equipment[j].SortOrder
	})
	return out, nil
}

func (s *Service) taskDTO(ctx context.Context, q *Queries, equipment VesselEquipment, tmpl PmsTaskTemplate, currentRH *float64) (EngineTaskDTO, error) {
	task := EngineTaskDTO{
		ID: tmpl.ID, Title: tmpl.Title, IntervalKind: tmpl.IntervalKind,
		CurrentRH: currentRH,
	}
	var intervalValue *int
	if tmpl.IntervalValue.Valid {
		value := int(tmpl.IntervalValue.Int32)
		intervalValue = &value
		task.IntervalValue = &value
	}
	var lastDone *time.Time
	var lastRH *float64
	execution, err := q.GetLatestActiveExecution(ctx, GetLatestActiveExecutionParams{
		VesselEquipmentID: equipment.ID,
		TaskTemplateID:    tmpl.ID,
	})
	if err == nil {
		done := execution.DoneOn.In(wib())
		lastDone = &done
		doneText := done.Format("2006-01-02")
		task.LastDoneOn = &doneText
		executionID := execution.ID
		task.LastExecutionID = &executionID
		if execution.RhAtDone.Valid {
			var value float64
			if _, scanErr := fmt.Sscanf(execution.RhAtDone.String, "%f", &value); scanErr == nil {
				lastRH = &value
				task.LastRHAtDone = &value
			}
		}
		switch tmpl.IntervalKind {
		case due.KindDaily:
			next := done.AddDate(0, 0, 1).Format("2006-01-02")
			task.NextDueOn = &next
		case due.KindWeekly:
			next := done.AddDate(0, 0, 7).Format("2006-01-02")
			task.NextDueOn = &next
		case due.KindWeeks:
			if intervalValue != nil {
				next := done.AddDate(0, 0, *intervalValue*7).Format("2006-01-02")
				task.NextDueOn = &next
			}
		case due.KindMonthly:
			next := done.AddDate(0, 1, 0).Format("2006-01-02")
			task.NextDueOn = &next
		case due.KindMonths:
			if intervalValue != nil {
				next := done.AddDate(0, *intervalValue, 0).Format("2006-01-02")
				task.NextDueOn = &next
			}
		case due.KindHours:
			if intervalValue != nil && lastRH != nil {
				next := *lastRH + float64(*intervalValue)
				task.NextDueRH = &next
			}
		}
	} else if !errors.Is(err, sql.ErrNoRows) {
		return EngineTaskDTO{}, err
	}
	effectiveCurrentRH := currentRH
	if effectiveCurrentRH == nil && lastRH != nil {
		effectiveCurrentRH = lastRH
	}
	task.Status = due.Evaluate(due.Input{
		IntervalKind: tmpl.IntervalKind, IntervalValue: intervalValue,
		Now: time.Now().In(wib()), Location: wib(),
		LastDoneOn: lastDone, LastRHAtDone: lastRH, CurrentRH: effectiveCurrentRH,
	})
	return task, nil
}

type CompleteEngineTaskInput struct {
	VesselEquipmentID string   `json:"vessel_equipment_id"`
	TaskTemplateID    string   `json:"task_template_id"`
	DoneOn            string   `json:"done_on"`
	RHAtDone          *float64 `json:"rh_at_done"`
	Note              string   `json:"note"`
}

func (s *Service) CompleteEngineTask(ctx context.Context, actor auth.Principal, in CompleteEngineTaskInput) (EngineOverviewDTO, error) {
	if actor.Role != auth.RoleKKM {
		return EngineOverviewDTO{}, ErrForbidden
	}
	q, err := s.q(s.db)
	if err != nil {
		return EngineOverviewDTO{}, err
	}
	equipment, err := q.GetVesselEquipmentByID(ctx, in.VesselEquipmentID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return EngineOverviewDTO{}, ErrNotFound
		}
		return EngineOverviewDTO{}, err
	}
	if !equipment.IsActive || !contains(actor.VesselIDs, equipment.VesselID) {
		return EngineOverviewDTO{}, ErrForbidden
	}
	template, err := q.GetEngineTaskTemplateByID(ctx, in.TaskTemplateID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return EngineOverviewDTO{}, ErrNotFound
		}
		return EngineOverviewDTO{}, err
	}
	if !template.IsActive || template.IsAdvisory || template.EquipmentTypeID != equipment.EquipmentTypeID {
		return EngineOverviewDTO{}, fmt.Errorf("%w: tugas tidak sesuai dengan peralatan", ErrValidation)
	}
	doneOn, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(in.DoneOn), wib())
	if strings.TrimSpace(in.DoneOn) == "" {
		now := time.Now().In(wib())
		doneOn = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, wib())
	} else if err != nil {
		return EngineOverviewDTO{}, fmt.Errorf("%w: tanggal pengerjaan tidak valid", ErrValidation)
	}
	today := time.Now().In(wib())
	today = time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, wib())
	if doneOn.After(today) {
		return EngineOverviewDTO{}, fmt.Errorf("%w: tanggal pengerjaan tidak boleh melewati hari ini", ErrValidation)
	}
	if template.IntervalKind == due.KindHours {
		currentRH, rhErr := s.resolveCurrentRH(ctx, q, equipment.VesselID, equipment)
		if rhErr != nil {
			return EngineOverviewDTO{}, rhErr
		}
		if currentRH == nil {
			return EngineOverviewDTO{}, fmt.Errorf("%w: running hours belum tersedia; isi RH pada Daily Report terlebih dahulu", ErrValidation)
		}
		in.RHAtDone = currentRH
	} else {
		in.RHAtDone = nil
	}
	latest, latestErr := q.GetLatestActiveExecution(ctx, GetLatestActiveExecutionParams{
		VesselEquipmentID: equipment.ID,
		TaskTemplateID:    template.ID,
	})
	if latestErr == nil && latest.DoneOn.In(wib()).Format("2006-01-02") == doneOn.Format("2006-01-02") {
		return EngineOverviewDTO{}, fmt.Errorf("%w: pekerjaan ini sudah dicatat pada tanggal tersebut", ErrValidation)
	}
	if latestErr != nil && !errors.Is(latestErr, sql.ErrNoRows) {
		return EngineOverviewDTO{}, latestErr
	}
	_, err = s.RecordExecution(ctx, actor, RecordExecutionInput{
		VesselEquipmentID: in.VesselEquipmentID,
		TaskTemplateID:    in.TaskTemplateID,
		DoneOn:            doneOn,
		RHAtDone:          in.RHAtDone,
		Note:              strings.TrimSpace(in.Note),
	})
	if err != nil {
		return EngineOverviewDTO{}, err
	}
	return s.EngineOverview(ctx, actor, equipment.VesselID)
}

func engineEquipmentOrder(label string) int {
	order := map[string]int{
		"Main Engine (PORT)":      1,
		"Gear Box (PORT)":         2,
		"Main Engine (STARBOARD)": 3,
		"Gear Box (STARBOARD)":    4,
		"Aux Engine No.1":         5,
		"Aux Engine No.2":         6,
		"Aux Engine No.3":         7,
		"Steering Gear":           8,
		"GS Pump":                 9,
		"Fuel Transfer Pump":      10,
		"Fresh Transfer Pump":     11,
		"Purifier MDO":            12,
		"Oli Water Separator":     13,
		"Tanki":                   14,
		"Winch Jangkar":           15,
	}
	if value, ok := order[label]; ok {
		return value
	}
	return 100
}

// TaskDueStatus is one computed due row (on read).
type TaskDueStatus struct {
	VesselEquipmentID string
	TaskTemplateID    string
	Title             string
	IntervalKind      string
	Status            string
}

// ComputeDueForVessel evaluates due status for all active non-advisory tasks on a vessel.
func (s *Service) ComputeDueForVessel(ctx context.Context, vesselID string, now time.Time) ([]TaskDueStatus, error) {
	q, err := s.q(s.db)
	if err != nil {
		return nil, err
	}
	equip, err := q.ListActiveVesselEquipment(ctx, vesselID)
	if err != nil {
		return nil, err
	}
	loc := wib()
	now = now.In(loc)

	typeCache := map[string][]PmsTaskTemplate{}
	var out []TaskDueStatus

	for _, ve := range equip {
		tmpls, ok := typeCache[ve.EquipmentTypeID]
		if !ok {
			tmpls, err = q.ListActiveEngineTaskTemplatesByType(ctx, ve.EquipmentTypeID)
			if err != nil {
				return nil, err
			}
			typeCache[ve.EquipmentTypeID] = tmpls
		}
		currentRH, err := s.resolveCurrentRH(ctx, q, vesselID, ve)
		if err != nil {
			return nil, err
		}

		for _, tmpl := range tmpls {
			if tmpl.IsAdvisory {
				continue
			}
			var lastDone *time.Time
			var lastRH *float64
			ex, err := q.GetLatestActiveExecution(ctx, GetLatestActiveExecutionParams{
				VesselEquipmentID: ve.ID,
				TaskTemplateID:    tmpl.ID,
			})
			if err == nil {
				d := ex.DoneOn.In(loc)
				lastDone = &d
				if ex.RhAtDone.Valid {
					var v float64
					if _, scanErr := fmt.Sscanf(ex.RhAtDone.String, "%f", &v); scanErr == nil {
						lastRH = &v
					}
				}
			} else if !errors.Is(err, sql.ErrNoRows) {
				return nil, err
			}

			var iv *int
			if tmpl.IntervalValue.Valid {
				v := int(tmpl.IntervalValue.Int32)
				iv = &v
			}
			st := due.Evaluate(due.Input{
				IntervalKind:  tmpl.IntervalKind,
				IntervalValue: iv,
				Now:           now,
				Location:      loc,
				LastDoneOn:    lastDone,
				LastRHAtDone:  lastRH,
				CurrentRH:     currentRH,
			})
			out = append(out, TaskDueStatus{
				VesselEquipmentID: ve.ID,
				TaskTemplateID:    tmpl.ID,
				Title:             tmpl.Title,
				IntervalKind:      tmpl.IntervalKind,
				Status:            st,
			})
		}
	}
	return out, nil
}

func (s *Service) resolveCurrentRH(ctx context.Context, q *Queries, vesselID string, ve VesselEquipment) (*float64, error) {
	if s.rh == nil {
		return nil, nil
	}
	src := ve
	if ve.RhSourceEquipmentID != nil {
		row, err := q.GetVesselEquipmentByID(ctx, *ve.RhSourceEquipmentID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return nil, nil
			}
			return nil, err
		}
		src = row
	}
	// Resolve equipment type code for RH column mapping.
	types, err := q.ListEquipmentTypes(ctx)
	if err != nil {
		return nil, err
	}
	var code string
	for _, et := range types {
		if et.ID == src.EquipmentTypeID {
			code = et.Code
			break
		}
	}
	if code != seed.TypeMainEngine && code != seed.TypeAuxEngine && code != seed.TypeGearBox {
		return nil, nil
	}
	kind := code
	if code == seed.TypeGearBox {
		kind = seed.TypeMainEngine
	}
	pos := ""
	if src.Position.Valid {
		pos = src.Position.String
	}
	return s.rh.CurrentRH(ctx, vesselID, kind, pos)
}

func dateOnlyWIB(t time.Time) time.Time {
	loc := wib()
	t = t.In(loc)
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}
