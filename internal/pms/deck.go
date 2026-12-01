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
)

type DeckImportRow struct {
	SourceNo      int
	CategoryOrder int
	Category      string
	Description   string
	IntervalKind  string
	IntervalValue *int
}

type DeckImportResult struct {
	Categories int `json:"categories"`
	Tasks      int `json:"tasks"`
	Vessels    int `json:"vessels"`
}

func (s *Service) ImportDeckTemplates(ctx context.Context, rows []DeckImportRow) (DeckImportResult, error) {
	if err := validateDeckImport(rows); err != nil {
		return DeckImportResult{}, err
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].SourceNo < rows[j].SourceNo })

	result := DeckImportResult{}
	err := platformdb.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		q, err := s.q(tx)
		if err != nil {
			return err
		}
		if err := q.DeactivateDeckTaskTemplates(ctx); err != nil {
			return fmt.Errorf("deactivate Deck templates: %w", err)
		}
		if err := q.DeactivateDeckVesselEquipment(ctx); err != nil {
			return fmt.Errorf("deactivate Deck equipment: %w", err)
		}

		typeIDs := map[int]string{}
		categoryNames := map[int]string{}
		for _, row := range rows {
			if _, exists := typeIDs[row.CategoryOrder]; exists {
				continue
			}
			code := fmt.Sprintf("DECK_C%02d", row.CategoryOrder)
			equipmentType, err := q.UpsertDeckEquipmentType(ctx, UpsertDeckEquipmentTypeParams{
				Code: code,
				Name: row.Category,
			})
			if err != nil {
				return fmt.Errorf("upsert Deck category %s: %w", code, err)
			}
			typeIDs[row.CategoryOrder] = equipmentType.ID
			categoryNames[row.CategoryOrder] = row.Category
			result.Categories++
			if err := audit.Record(ctx, tx, audit.Entry{
				ActorLabel: "import-deck-pms",
				Action:     "pms_equipment_type.upsert",
				EntityType: "pms_equipment_type",
				EntityID:   equipmentType.ID,
				NewValue: mustJSON(map[string]any{
					"code": code, "name": row.Category, "department": DeptDeck,
				}),
				Source: "deck_pms_import",
			}); err != nil {
				return err
			}
		}

		for _, row := range rows {
			var intervalValue sql.NullInt32
			if row.IntervalValue != nil {
				intervalValue = sql.NullInt32{Int32: int32(*row.IntervalValue), Valid: true}
			}
			code := fmt.Sprintf("DECK-%03d", row.SourceNo)
			template, err := q.UpsertDeckTaskTemplate(ctx, UpsertDeckTaskTemplateParams{
				Code:            sql.NullString{String: code, Valid: true},
				EquipmentTypeID: typeIDs[row.CategoryOrder],
				Title:           row.Description,
				IntervalKind:    row.IntervalKind,
				IntervalValue:   intervalValue,
				SortOrder:       int32(row.SourceNo),
			})
			if err != nil {
				return fmt.Errorf("upsert Deck task %s: %w", code, err)
			}
			result.Tasks++
			if err := audit.Record(ctx, tx, audit.Entry{
				ActorLabel: "import-deck-pms",
				Action:     "pms_task_template.upsert",
				EntityType: "pms_task_template",
				EntityID:   template.ID,
				NewValue: mustJSON(map[string]any{
					"code": code, "category_order": row.CategoryOrder,
					"interval_kind": row.IntervalKind, "interval_value": row.IntervalValue,
				}),
				Source: "deck_pms_import",
			}); err != nil {
				return err
			}
		}

		vessels, err := q.ListActiveVesselsForPMS(ctx)
		if err != nil {
			return err
		}
		categoryOrders := make([]int, 0, len(typeIDs))
		for order := range typeIDs {
			categoryOrders = append(categoryOrders, order)
		}
		sort.Ints(categoryOrders)
		for _, vessel := range vessels {
			for _, order := range categoryOrders {
				equipment, err := q.UpsertDeckVesselEquipment(ctx, UpsertDeckVesselEquipmentParams{
					VesselID:        vessel.ID,
					EquipmentTypeID: typeIDs[order],
					Label:           categoryNames[order],
				})
				if err != nil {
					return fmt.Errorf("upsert Deck category for vessel %s: %w", vessel.Name, err)
				}
				if err := audit.Record(ctx, tx, audit.Entry{
					ActorLabel: "import-deck-pms",
					Action:     "vessel_equipment.upsert",
					EntityType: "vessel_equipment",
					EntityID:   equipment.ID,
					NewValue: mustJSON(map[string]any{
						"vessel_id": vessel.ID, "category_order": order, "department": DeptDeck,
					}),
					Source: "deck_pms_import",
				}); err != nil {
					return err
				}
			}
			result.Vessels++
		}
		return nil
	})
	return result, err
}

func validateDeckImport(rows []DeckImportRow) error {
	if len(rows) == 0 {
		return fmt.Errorf("%w: file import Deck kosong", ErrValidation)
	}
	sourceNumbers := map[int]bool{}
	categoryNames := map[int]string{}
	for _, row := range rows {
		if row.SourceNo <= 0 || sourceNumbers[row.SourceNo] {
			return fmt.Errorf("%w: nomor tugas Deck tidak valid atau duplikat", ErrValidation)
		}
		sourceNumbers[row.SourceNo] = true
		if row.CategoryOrder <= 0 || strings.TrimSpace(row.Category) == "" {
			return fmt.Errorf("%w: kategori Deck tidak valid", ErrValidation)
		}
		if existing := categoryNames[row.CategoryOrder]; existing != "" && existing != strings.TrimSpace(row.Category) {
			return fmt.Errorf("%w: urutan kategori Deck digunakan oleh nama berbeda", ErrValidation)
		}
		categoryNames[row.CategoryOrder] = strings.TrimSpace(row.Category)
		if strings.TrimSpace(row.Description) == "" {
			return fmt.Errorf("%w: deskripsi tugas Deck wajib diisi", ErrValidation)
		}
		if err := validateDeckInterval(row.IntervalKind, row.IntervalValue); err != nil {
			return err
		}
	}
	return nil
}

func validateDeckInterval(kind string, value *int) error {
	switch kind {
	case "DAILY", "WEEKLY", "MONTHLY":
		if value != nil {
			return fmt.Errorf("%w: interval %s tidak memakai nilai", ErrValidation, kind)
		}
	case "WEEKS", "MONTHS":
		if value == nil || *value <= 0 {
			return fmt.Errorf("%w: interval %s memerlukan nilai positif", ErrValidation, kind)
		}
	default:
		return fmt.Errorf("%w: interval Deck %s tidak dikenal", ErrValidation, kind)
	}
	return nil
}

type DeckCategoryDTO struct {
	ID        string          `json:"id"`
	VesselID  string          `json:"vessel_id"`
	Label     string          `json:"label"`
	SortOrder int             `json:"sort_order"`
	Tasks     []EngineTaskDTO `json:"tasks"`
}

type DeckOverviewDTO struct {
	VesselID   string            `json:"vessel_id"`
	VesselName string            `json:"vessel_name"`
	Categories []DeckCategoryDTO `json:"categories"`
}

func (s *Service) DeckOverview(ctx context.Context, actor auth.Principal, vesselID string) (DeckOverviewDTO, error) {
	if strings.TrimSpace(vesselID) == "" {
		if actor.Role != auth.RoleKKM || len(actor.VesselIDs) == 0 {
			return DeckOverviewDTO{}, fmt.Errorf("%w: kapal wajib dipilih", ErrValidation)
		}
		vesselID = actor.VesselIDs[0]
	}
	if actor.Role == auth.RoleKKM {
		if !contains(actor.VesselIDs, vesselID) {
			return DeckOverviewDTO{}, ErrForbidden
		}
	} else if actor.Role != auth.RoleAdmin {
		return DeckOverviewDTO{}, ErrForbidden
	}

	q, err := s.q(s.db)
	if err != nil {
		return DeckOverviewDTO{}, err
	}
	vessel, err := q.GetVesselForPMS(ctx, vesselID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return DeckOverviewDTO{}, ErrNotFound
		}
		return DeckOverviewDTO{}, err
	}
	equipment, err := q.ListDeckVesselEquipment(ctx, vesselID)
	if err != nil {
		return DeckOverviewDTO{}, err
	}
	types, err := q.ListEquipmentTypes(ctx)
	if err != nil {
		return DeckOverviewDTO{}, err
	}
	typeCodes := make(map[string]string, len(types))
	for _, equipmentType := range types {
		typeCodes[equipmentType.ID] = equipmentType.Code
	}

	out := DeckOverviewDTO{
		VesselID: vessel.ID, VesselName: vessel.Name,
		Categories: make([]DeckCategoryDTO, 0, len(equipment)),
	}
	for _, item := range equipment {
		category := DeckCategoryDTO{
			ID: item.ID, VesselID: item.VesselID, Label: item.Label,
			SortOrder: deckCategoryOrder(typeCodes[item.EquipmentTypeID]),
			Tasks:     make([]EngineTaskDTO, 0),
		}
		templates, err := q.ListActiveEngineTaskTemplatesByType(ctx, item.EquipmentTypeID)
		if err != nil {
			return DeckOverviewDTO{}, err
		}
		for _, template := range templates {
			task, err := s.taskDTO(ctx, q, item, template, nil)
			if err != nil {
				return DeckOverviewDTO{}, err
			}
			category.Tasks = append(category.Tasks, task)
		}
		out.Categories = append(out.Categories, category)
	}
	sort.SliceStable(out.Categories, func(i, j int) bool {
		return out.Categories[i].SortOrder < out.Categories[j].SortOrder
	})
	return out, nil
}

type CompleteDeckTaskInput struct {
	VesselEquipmentID string `json:"vessel_equipment_id"`
	TaskTemplateID    string `json:"task_template_id"`
}

func (s *Service) CompleteDeckTask(ctx context.Context, actor auth.Principal, input CompleteDeckTaskInput) (DeckOverviewDTO, error) {
	if actor.Role != auth.RoleKKM {
		return DeckOverviewDTO{}, ErrForbidden
	}
	q, err := s.q(s.db)
	if err != nil {
		return DeckOverviewDTO{}, err
	}
	equipment, err := q.GetVesselEquipmentByID(ctx, input.VesselEquipmentID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return DeckOverviewDTO{}, ErrNotFound
		}
		return DeckOverviewDTO{}, err
	}
	if !equipment.IsActive || !contains(actor.VesselIDs, equipment.VesselID) {
		return DeckOverviewDTO{}, ErrForbidden
	}
	deckType := false
	types, err := q.ListEquipmentTypes(ctx)
	if err != nil {
		return DeckOverviewDTO{}, err
	}
	for _, equipmentType := range types {
		if equipmentType.ID == equipment.EquipmentTypeID && equipmentType.Department == DeptDeck {
			deckType = true
			break
		}
	}
	if !deckType {
		return DeckOverviewDTO{}, fmt.Errorf("%w: kategori bukan PMS Deck", ErrValidation)
	}
	template, err := q.GetEngineTaskTemplateByID(ctx, input.TaskTemplateID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return DeckOverviewDTO{}, ErrNotFound
		}
		return DeckOverviewDTO{}, err
	}
	if !template.IsActive || template.EquipmentTypeID != equipment.EquipmentTypeID || template.IntervalKind == "HOURS" {
		return DeckOverviewDTO{}, fmt.Errorf("%w: tugas tidak sesuai dengan kategori Deck", ErrValidation)
	}
	now := time.Now().In(wib())
	doneOn := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, wib())
	latest, latestErr := q.GetLatestActiveExecution(ctx, GetLatestActiveExecutionParams{
		VesselEquipmentID: equipment.ID,
		TaskTemplateID:    template.ID,
	})
	if latestErr == nil && latest.DoneOn.In(wib()).Format("2006-01-02") == doneOn.Format("2006-01-02") {
		return DeckOverviewDTO{}, fmt.Errorf("%w: pekerjaan ini sudah dicatat hari ini", ErrValidation)
	}
	if latestErr != nil && !errors.Is(latestErr, sql.ErrNoRows) {
		return DeckOverviewDTO{}, latestErr
	}
	if _, err := s.RecordExecution(ctx, actor, RecordExecutionInput{
		VesselEquipmentID: equipment.ID,
		TaskTemplateID:    template.ID,
		DoneOn:            doneOn,
	}); err != nil {
		return DeckOverviewDTO{}, err
	}
	return s.DeckOverview(ctx, actor, equipment.VesselID)
}

func deckCategoryOrder(code string) int {
	var order int
	if _, err := fmt.Sscanf(code, "DECK_C%02d", &order); err != nil {
		return 1000
	}
	return order
}
