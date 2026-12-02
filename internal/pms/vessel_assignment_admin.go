package pms

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/diuk-solution/best-fleet/internal/audit"
	"github.com/diuk-solution/best-fleet/internal/auth"
	platformdb "github.com/diuk-solution/best-fleet/internal/platform/db"
)

type VesselDeckCategoryAssignmentDTO struct {
	EquipmentTypeID   string `json:"equipment_type_id"`
	EquipmentTypeCode string `json:"equipment_type_code"`
	EquipmentTypeName string `json:"equipment_type_name"`
	VesselEquipmentID string `json:"vessel_equipment_id,omitempty"`
	Enabled           bool   `json:"enabled"`
}

type VesselEngineSlotAssignmentDTO struct {
	VesselEquipmentID string  `json:"vessel_equipment_id,omitempty"`
	VesselLabel       string  `json:"vessel_label"`
	Position          *string `json:"position"`
	EquipmentTypeID   string  `json:"equipment_type_id"`
	EquipmentTypeCode string  `json:"equipment_type_code"`
	EquipmentTypeName string  `json:"equipment_type_name"`
	Enabled           bool    `json:"enabled"`
}

type VesselPMSAssignmentDTO struct {
	VesselID     string                            `json:"vessel_id"`
	VesselName   string                            `json:"vessel_name"`
	Department   string                            `json:"department"`
	DeckItems    []VesselDeckCategoryAssignmentDTO `json:"deck_items,omitempty"`
	EngineItems  []VesselEngineSlotAssignmentDTO   `json:"engine_items,omitempty"`
	EngineSeeded bool                              `json:"engine_seeded"`
}

func (s *Service) VesselPMSAssignmentAdmin(ctx context.Context, actor auth.Principal, vesselID, department string) (*VesselPMSAssignmentDTO, error) {
	if err := s.requireAdmin(actor); err != nil {
		return nil, err
	}
	dept := strings.ToLower(strings.TrimSpace(department))
	if dept != DeptEngine && dept != DeptDeck {
		return nil, fmt.Errorf("%w: pilih departemen Engine atau Deck", ErrValidation)
	}
	vesselID = strings.TrimSpace(vesselID)
	if vesselID == "" {
		return nil, fmt.Errorf("%w: kapal wajib dipilih", ErrValidation)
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

	out := &VesselPMSAssignmentDTO{
		VesselID:   vessel.ID,
		VesselName: vessel.Name,
		Department: dept,
	}

	if dept == DeptDeck {
		rows, err := q.ListDeckCategoryAssignment(ctx, vesselID)
		if err != nil {
			return nil, err
		}
		out.DeckItems = make([]VesselDeckCategoryAssignmentDTO, 0, len(rows))
		for _, r := range rows {
			item := VesselDeckCategoryAssignmentDTO{
				EquipmentTypeID:   r.EquipmentTypeID,
				EquipmentTypeCode: r.EquipmentTypeCode,
				EquipmentTypeName: r.EquipmentTypeName,
				Enabled:           r.Enabled,
			}
			if r.VesselEquipmentID != "" {
				item.VesselEquipmentID = r.VesselEquipmentID
			}
			out.DeckItems = append(out.DeckItems, item)
		}
		return out, nil
	}

	n, err := q.CountVesselEquipment(ctx, vesselID)
	if err != nil {
		return nil, err
	}
	out.EngineSeeded = n > 0

	rows, err := q.ListEngineVesselEquipmentAdmin(ctx, vesselID)
	if err != nil {
		return nil, err
	}
	out.EngineItems = make([]VesselEngineSlotAssignmentDTO, 0, len(rows))
	typeOnVessel := make(map[string]bool, len(rows))
	for _, r := range rows {
		typeOnVessel[r.EquipmentTypeID] = true
		item := VesselEngineSlotAssignmentDTO{
			VesselEquipmentID: r.VesselEquipmentID,
			VesselLabel:       r.VesselLabel,
			EquipmentTypeID:   r.EquipmentTypeID,
			EquipmentTypeCode: r.EquipmentTypeCode,
			EquipmentTypeName: r.EquipmentTypeName,
			Enabled:           r.Enabled,
		}
		if r.Position.Valid {
			pos := r.Position.String
			item.Position = &pos
		}
		out.EngineItems = append(out.EngineItems, item)
	}

	// New Engine categories (master catalog) with no slot on this vessel yet — show unchecked, like Deck.
	if out.EngineSeeded {
		types, err := q.ListEquipmentTypesByDepartment(ctx, DeptEngine)
		if err != nil {
			return nil, err
		}
		for _, et := range types {
			if typeOnVessel[et.ID] {
				continue
			}
			out.EngineItems = append(out.EngineItems, VesselEngineSlotAssignmentDTO{
				VesselLabel:       et.Name,
				EquipmentTypeID:   et.ID,
				EquipmentTypeCode: et.Code,
				EquipmentTypeName: et.Name,
				Enabled:           false,
			})
		}
		sort.SliceStable(out.EngineItems, func(i, j int) bool {
			return strings.ToLower(out.EngineItems[i].VesselLabel) < strings.ToLower(out.EngineItems[j].VesselLabel)
		})
	}
	return out, nil
}

func (s *Service) SetVesselDeckCategory(ctx context.Context, actor auth.Principal, vesselID, equipmentTypeID string, enabled bool) (*VesselPMSAssignmentDTO, error) {
	if err := s.requireAdmin(actor); err != nil {
		return nil, err
	}
	err := platformdb.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		q, qErr := s.q(tx)
		if qErr != nil {
			return qErr
		}
		et, err := q.GetEquipmentTypeByID(ctx, equipmentTypeID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrNotFound
			}
			return err
		}
		if et.Department != DeptDeck {
			return fmt.Errorf("%w: kategori bukan Deck", ErrValidation)
		}
		if _, err := q.GetVesselForPMS(ctx, vesselID); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrNotFound
			}
			return err
		}

		existing, err := q.GetVesselEquipmentByVesselAndType(ctx, GetVesselEquipmentByVesselAndTypeParams{
			VesselID: vesselID, EquipmentTypeID: equipmentTypeID,
		})
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}

		var entityID string
		var action string
		if enabled {
			if errors.Is(err, sql.ErrNoRows) {
				row, insErr := q.UpsertDeckVesselEquipment(ctx, UpsertDeckVesselEquipmentParams{
					VesselID: vesselID, EquipmentTypeID: equipmentTypeID, Label: et.Name,
				})
				if insErr != nil {
					return insErr
				}
				entityID = row.ID
				action = "vessel_equipment.create"
			} else {
				row, actErr := q.ActivateVesselEquipment(ctx, existing.ID)
				if actErr != nil {
					return actErr
				}
				entityID = row.ID
				action = "vessel_equipment.activate"
			}
		} else {
			if errors.Is(err, sql.ErrNoRows) {
				return nil
			}
			row, deactErr := q.DeactivateVesselEquipment(ctx, existing.ID)
			if deactErr != nil {
				return deactErr
			}
			entityID = row.ID
			action = "vessel_equipment.deactivate"
		}

		if entityID == "" {
			return nil
		}
		return audit.Record(ctx, tx, audit.Entry{
			ActorUserID: &actor.UserID,
			ActorLabel:  actor.DisplayName,
			Action:      action,
			EntityType:  "vessel_equipment",
			EntityID:    entityID,
			NewValue:    mustJSON(map[string]any{"vessel_id": vesselID, "equipment_type_id": equipmentTypeID, "enabled": enabled}),
			Source:      "admin_ui",
		})
	})
	if err != nil {
		return nil, err
	}
	return s.VesselPMSAssignmentAdmin(ctx, actor, vesselID, DeptDeck)
}

func (s *Service) SetVesselEngineCategory(ctx context.Context, actor auth.Principal, vesselID, equipmentTypeID string, enabled bool) (*VesselPMSAssignmentDTO, error) {
	if err := s.requireAdmin(actor); err != nil {
		return nil, err
	}
	err := platformdb.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		q, qErr := s.q(tx)
		if qErr != nil {
			return qErr
		}
		et, err := q.GetEquipmentTypeByID(ctx, equipmentTypeID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrNotFound
			}
			return err
		}
		if et.Department != DeptEngine {
			return fmt.Errorf("%w: kategori bukan Engine", ErrValidation)
		}
		if _, err := q.GetVesselForPMS(ctx, vesselID); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrNotFound
			}
			return err
		}

		_, err = q.GetVesselEquipmentByVesselAndType(ctx, GetVesselEquipmentByVesselAndTypeParams{
			VesselID: vesselID, EquipmentTypeID: equipmentTypeID,
		})
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("%w: kategori ini sudah punya slot di kapal; gunakan baris slot yang ada", ErrValidation)
		}

		if !enabled {
			return nil
		}

		row, insErr := q.InsertVesselEquipment(ctx, InsertVesselEquipmentParams{
			VesselID:        vesselID,
			EquipmentTypeID: equipmentTypeID,
			Label:           et.Name,
			Position:        sql.NullString{},
			IsActive:        true,
		})
		if insErr != nil {
			return insErr
		}
		return audit.Record(ctx, tx, audit.Entry{
			ActorUserID: &actor.UserID,
			ActorLabel:  actor.DisplayName,
			Action:      "vessel_equipment.create",
			EntityType:  "vessel_equipment",
			EntityID:    row.ID,
			NewValue:    mustJSON(map[string]any{"vessel_id": vesselID, "equipment_type_id": equipmentTypeID, "enabled": true}),
			Source:      "admin_ui",
		})
	})
	if err != nil {
		return nil, err
	}
	return s.VesselPMSAssignmentAdmin(ctx, actor, vesselID, DeptEngine)
}

func (s *Service) SetVesselEngineSlot(ctx context.Context, actor auth.Principal, vesselEquipmentID string, enabled bool) (*VesselPMSAssignmentDTO, error) {
	if err := s.requireAdmin(actor); err != nil {
		return nil, err
	}
	var vesselID string
	err := platformdb.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		q, qErr := s.q(tx)
		if qErr != nil {
			return qErr
		}
		row, err := q.GetVesselEquipmentByID(ctx, vesselEquipmentID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrNotFound
			}
			return err
		}
		vesselID = row.VesselID
		et, err := q.GetEquipmentTypeByID(ctx, row.EquipmentTypeID)
		if err != nil {
			return err
		}
		if et.Department != DeptEngine {
			return fmt.Errorf("%w: slot bukan Engine", ErrValidation)
		}

		var updated VesselEquipment
		var action string
		if enabled {
			updated, err = q.ActivateVesselEquipment(ctx, row.ID)
			action = "vessel_equipment.activate"
		} else {
			updated, err = q.DeactivateVesselEquipment(ctx, row.ID)
			action = "vessel_equipment.deactivate"
		}
		if err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{
			ActorUserID: &actor.UserID,
			ActorLabel:  actor.DisplayName,
			Action:      action,
			EntityType:  "vessel_equipment",
			EntityID:    updated.ID,
			NewValue:    mustJSON(map[string]any{"enabled": enabled, "label": updated.Label}),
			Source:      "admin_ui",
		})
	})
	if err != nil {
		return nil, err
	}
	return s.VesselPMSAssignmentAdmin(ctx, actor, vesselID, DeptEngine)
}

func (s *Service) SeedVesselEngineAdmin(ctx context.Context, actor auth.Principal, vesselID string, ae3Active bool) (*VesselPMSAssignmentDTO, error) {
	if err := s.requireAdmin(actor); err != nil {
		return nil, err
	}
	if err := s.SeedVesselEquipment(ctx, vesselID, ae3Active); err != nil {
		return nil, err
	}
	return s.VesselPMSAssignmentAdmin(ctx, actor, vesselID, DeptEngine)
}
