package pms

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/diuk-solution/best-fleet/internal/audit"
	"github.com/diuk-solution/best-fleet/internal/auth"
	platformdb "github.com/diuk-solution/best-fleet/internal/platform/db"
	"github.com/diuk-solution/best-fleet/internal/pms/due"
)

type CategoryTaskInput struct {
	TaskTemplateID string `json:"task_template_id"`
	Checked        bool   `json:"checked"`
}

type SaveCategoryInput struct {
	Items []CategoryTaskInput `json:"items"`
}

func (s *Service) SaveCategoryChecklist(
	ctx context.Context,
	actor auth.Principal,
	equipmentID string,
	department string,
	input SaveCategoryInput,
) error {
	if actor.Role != auth.RoleKKM {
		return ErrForbidden
	}
	if len(input.Items) == 0 {
		return fmt.Errorf("%w: daftar pekerjaan wajib diisi", ErrValidation)
	}

	return platformdb.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		q, err := s.q(tx)
		if err != nil {
			return err
		}
		equipment, err := q.GetVesselEquipmentByID(ctx, equipmentID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrNotFound
			}
			return err
		}
		if !equipment.IsActive || !contains(actor.VesselIDs, equipment.VesselID) {
			return ErrForbidden
		}

		types, err := q.ListEquipmentTypes(ctx)
		if err != nil {
			return err
		}
		actualDepartment := ""
		for _, equipmentType := range types {
			if equipmentType.ID == equipment.EquipmentTypeID {
				actualDepartment = equipmentType.Department
				break
			}
		}
		if actualDepartment != department {
			return fmt.Errorf("%w: kategori tidak sesuai dengan departemen PMS", ErrValidation)
		}

		templates, err := q.ListActiveEngineTaskTemplatesByType(ctx, equipment.EquipmentTypeID)
		if err != nil {
			return err
		}
		expected := make(map[string]PmsTaskTemplate, len(templates))
		for _, template := range templates {
			if !template.IsAdvisory {
				expected[template.ID] = template
			}
		}
		requested := make(map[string]bool, len(input.Items))
		for _, item := range input.Items {
			if _, duplicate := requested[item.TaskTemplateID]; duplicate {
				return fmt.Errorf("%w: pekerjaan duplikat", ErrValidation)
			}
			if _, exists := expected[item.TaskTemplateID]; !exists {
				return fmt.Errorf("%w: pekerjaan tidak sesuai dengan kategori", ErrValidation)
			}
			requested[item.TaskTemplateID] = item.Checked
		}
		if len(requested) != len(expected) {
			return fmt.Errorf("%w: seluruh pekerjaan kategori wajib dikirim", ErrValidation)
		}

		var currentRH *float64
		if department == DeptEngine {
			currentRH, err = s.resolveCurrentRH(ctx, q, equipment.VesselID, equipment)
			if err != nil {
				return err
			}
		}
		now := time.Now().In(wib())
		doneOn := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, wib())

		for taskID, shouldBeChecked := range requested {
			template := expected[taskID]
			if shouldBeChecked {
				latest, latestErr := q.GetLatestActiveExecution(ctx, GetLatestActiveExecutionParams{
					VesselEquipmentID: equipment.ID,
					TaskTemplateID:    template.ID,
				})
				if latestErr == nil && sameCalendarDay(latest.DoneOn, doneOn) {
					continue
				}
				if latestErr != nil && !errors.Is(latestErr, sql.ErrNoRows) {
					return latestErr
				}
				task, err := s.taskDTO(ctx, q, equipment, template, currentRH)
				if err != nil {
					return err
				}
				// Still within interval (mingguan/bulanan): keep last done_on, do not stamp again.
				if task.Status == due.StatusSelesai {
					continue
				}
				var rh sql.NullString
				if template.IntervalKind == due.KindHours {
					if currentRH == nil {
						return fmt.Errorf(
							"%w: running hours belum tersedia; isi RH pada Daily Report terlebih dahulu",
							ErrValidation,
						)
					}
					rh = sql.NullString{String: fmt.Sprintf("%.1f", *currentRH), Valid: true}
				}
				execution, err := q.InsertPMSExecution(ctx, InsertPMSExecutionParams{
					VesselEquipmentID: equipment.ID,
					TaskTemplateID:    template.ID,
					DoneOn:            dateOnlyWIB(doneOn),
					RhAtDone:          rh,
					Note:              "",
					DoneByUserID:      &actor.UserID,
				})
				if err != nil {
					return fmt.Errorf("insert execution: %w", err)
				}
				if err := audit.Record(ctx, tx, audit.Entry{
					ActorUserID: &actor.UserID,
					ActorLabel:  actor.Username,
					Action:      "pms_execution.create",
					EntityType:  "pms_execution",
					EntityID:    execution.ID,
					NewValue: mustJSON(map[string]any{
						"vessel_equipment_id": equipment.ID,
						"task_template_id":    template.ID,
						"done_on":             doneOn.Format("2006-01-02"),
					}),
					Source: "api",
				}); err != nil {
					return err
				}
				continue
			}

			task, err := s.taskDTO(ctx, q, equipment, template, currentRH)
			if err != nil {
				return err
			}
			if task.LastExecutionID == nil {
				continue
			}
			execution, err := q.VoidPMSExecution(ctx, *task.LastExecutionID)
			if err != nil {
				if errors.Is(err, sql.ErrNoRows) {
					continue
				}
				return err
			}
			if err := audit.Record(ctx, tx, audit.Entry{
				ActorUserID: &actor.UserID,
				ActorLabel:  actor.Username,
				Action:      "pms_execution.void",
				EntityType:  "pms_execution",
				EntityID:    execution.ID,
				NewValue: mustJSON(map[string]any{
					"reason": "unchecked_in_category_checklist",
				}),
				Source: "api",
			}); err != nil {
				return err
			}
		}
		return nil
	})
}
