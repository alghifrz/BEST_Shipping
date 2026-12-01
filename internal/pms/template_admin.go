package pms

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/diuk-solution/best-fleet/internal/audit"
	"github.com/diuk-solution/best-fleet/internal/auth"
	platformdb "github.com/diuk-solution/best-fleet/internal/platform/db"
	"github.com/diuk-solution/best-fleet/internal/pms/due"
)

var equipmentCodePattern = regexp.MustCompile(`^[A-Z0-9_]+$`)

type CreatePMSCategoryInput struct {
	Department string `json:"department"`
	Code       string `json:"code"`
	Name       string `json:"name"`
}

type UpdatePMSCategoryInput struct {
	Name string `json:"name"`
}

type SavePMSTaskTemplateInput struct {
	EquipmentTypeID string `json:"equipment_type_id"`
	Title           string `json:"title"`
	Code            string `json:"code"`
	IntervalKind    string `json:"interval_kind"`
	IntervalValue   *int32 `json:"interval_value"`
	IsAdvisory      bool   `json:"is_advisory"`
	IsActive        bool   `json:"is_active"`
}

type UpdatePMSTaskTemplateInput struct {
	Title         string `json:"title"`
	Code          string `json:"code"`
	IntervalKind  string `json:"interval_kind"`
	IntervalValue *int32 `json:"interval_value"`
	IsAdvisory    bool   `json:"is_advisory"`
	IsActive      bool   `json:"is_active"`
}

func normalizeEquipmentCode(code string) (string, error) {
	c := strings.ToUpper(strings.TrimSpace(code))
	if !equipmentCodePattern.MatchString(c) {
		return "", fmt.Errorf("%w: kode kategori huruf besar, angka, dan underscore saja", ErrValidation)
	}
	return c, nil
}

func normalizeTaskCode(code string, fallback string) (sql.NullString, error) {
	c := strings.TrimSpace(code)
	if c == "" {
		if fallback == "" {
			return sql.NullString{}, nil
		}
		c = fallback
	}
	if len(c) > 64 {
		return sql.NullString{}, fmt.Errorf("%w: kode pekerjaan maksimal 64 karakter", ErrValidation)
	}
	return sql.NullString{String: c, Valid: true}, nil
}

func normalizeInterval(kind string, value *int32) (string, sql.NullInt32, error) {
	k := strings.ToUpper(strings.TrimSpace(kind))
	switch k {
	case due.KindDaily, due.KindWeekly, due.KindMonthly:
		return k, sql.NullInt32{}, nil
	case due.KindWeeks, due.KindMonths, due.KindHours:
		if value == nil || *value <= 0 {
			return "", sql.NullInt32{}, fmt.Errorf("%w: interval %s wajib punya nilai positif", ErrValidation, k)
		}
		return k, sql.NullInt32{Int32: *value, Valid: true}, nil
	default:
		return "", sql.NullInt32{}, fmt.Errorf("%w: jenis interval tidak dikenal", ErrValidation)
	}
}

func (s *Service) requireAdmin(actor auth.Principal) error {
	if actor.Role != auth.RoleAdmin {
		return ErrForbidden
	}
	return nil
}

func (s *Service) CreatePMSCategory(ctx context.Context, actor auth.Principal, in CreatePMSCategoryInput) (*PMSTemplateCatalogDTO, error) {
	if err := s.requireAdmin(actor); err != nil {
		return nil, err
	}
	dept := strings.ToLower(strings.TrimSpace(in.Department))
	if dept != DeptEngine && dept != DeptDeck {
		return nil, fmt.Errorf("%w: pilih departemen Engine atau Deck", ErrValidation)
	}
	code, err := normalizeEquipmentCode(in.Code)
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, fmt.Errorf("%w: nama kategori wajib diisi", ErrValidation)
	}

	var catID string
	err = platformdb.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		q, qErr := s.q(tx)
		if qErr != nil {
			return qErr
		}
		row, insertErr := q.InsertEquipmentTypeDept(ctx, InsertEquipmentTypeDeptParams{
			Code: code, Name: name, Department: dept,
		})
		if insertErr != nil {
			return insertErr
		}
		catID = row.ID
		return audit.Record(ctx, tx, audit.Entry{
			ActorUserID: &actor.UserID,
			ActorLabel:  actor.DisplayName,
			Action:      "pms_equipment_type.create",
			EntityType:  "pms_equipment_type",
			EntityID:    row.ID,
			NewValue:    mustJSON(map[string]any{"code": code, "name": name, "department": dept}),
			Source:      "admin_ui",
		})
	})
	if err != nil {
		return nil, err
	}
	_ = catID
	return s.TemplateCatalogAdmin(ctx, actor, dept)
}

func (s *Service) UpdatePMSCategory(ctx context.Context, actor auth.Principal, categoryID string, in UpdatePMSCategoryInput) (*PMSTemplateCatalogDTO, error) {
	if err := s.requireAdmin(actor); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, fmt.Errorf("%w: nama kategori wajib diisi", ErrValidation)
	}
	var dept string
	err := platformdb.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		q, qErr := s.q(tx)
		if qErr != nil {
			return qErr
		}
		before, getErr := q.GetEquipmentTypeByID(ctx, categoryID)
		if getErr != nil {
			if errors.Is(getErr, sql.ErrNoRows) {
				return ErrNotFound
			}
			return getErr
		}
		dept = before.Department
		row, updErr := q.UpdateEquipmentTypeName(ctx, UpdateEquipmentTypeNameParams{ID: categoryID, Name: name})
		if updErr != nil {
			return updErr
		}
		return audit.Record(ctx, tx, audit.Entry{
			ActorUserID: &actor.UserID,
			ActorLabel:  actor.DisplayName,
			Action:      "pms_equipment_type.update",
			EntityType:  "pms_equipment_type",
			EntityID:    row.ID,
			OldValue:    mustJSON(map[string]any{"name": before.Name}),
			NewValue:    mustJSON(map[string]any{"name": row.Name}),
			Source:      "admin_ui",
		})
	})
	if err != nil {
		return nil, err
	}
	return s.TemplateCatalogAdmin(ctx, actor, dept)
}

func (s *Service) CreatePMSTaskTemplate(ctx context.Context, actor auth.Principal, in SavePMSTaskTemplateInput) (*PMSTemplateCatalogDTO, error) {
	if err := s.requireAdmin(actor); err != nil {
		return nil, err
	}
	title := strings.TrimSpace(in.Title)
	if title == "" {
		return nil, fmt.Errorf("%w: judul pekerjaan wajib diisi", ErrValidation)
	}
	kind, iv, err := normalizeInterval(in.IntervalKind, in.IntervalValue)
	if err != nil {
		return nil, err
	}

	var dept string
	err = platformdb.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		q, qErr := s.q(tx)
		if qErr != nil {
			return qErr
		}
		et, getErr := q.GetEquipmentTypeByID(ctx, in.EquipmentTypeID)
		if getErr != nil {
			if errors.Is(getErr, sql.ErrNoRows) {
				return ErrNotFound
			}
			return getErr
		}
		dept = et.Department
		maxOrder, err := q.MaxTaskSortOrder(ctx, in.EquipmentTypeID)
		if err != nil {
			return err
		}
		code, codeErr := normalizeTaskCode(in.Code, "")
		if codeErr != nil {
			return codeErr
		}
		row, insertErr := q.InsertPMSTaskTemplate(ctx, InsertPMSTaskTemplateParams{
			EquipmentTypeID: in.EquipmentTypeID,
			Title:           title,
			Code:            code,
			IntervalKind:    kind,
			IntervalValue:   iv,
			SortOrder:       maxOrder + 1,
			IsAdvisory:      in.IsAdvisory,
			IsActive:        true,
		})
		if insertErr != nil {
			return insertErr
		}
		return audit.Record(ctx, tx, audit.Entry{
			ActorUserID: &actor.UserID,
			ActorLabel:  actor.DisplayName,
			Action:      "pms_task_template.create",
			EntityType:  "pms_task_template",
			EntityID:    row.ID,
			NewValue:    mustJSON(map[string]any{"title": title, "interval_kind": kind, "equipment_type_id": in.EquipmentTypeID}),
			Source:      "admin_ui",
		})
	})
	if err != nil {
		return nil, err
	}
	return s.TemplateCatalogAdmin(ctx, actor, dept)
}

func (s *Service) UpdatePMSTaskTemplate(ctx context.Context, actor auth.Principal, taskID string, in UpdatePMSTaskTemplateInput) (*PMSTemplateCatalogDTO, error) {
	if err := s.requireAdmin(actor); err != nil {
		return nil, err
	}
	title := strings.TrimSpace(in.Title)
	if title == "" {
		return nil, fmt.Errorf("%w: judul pekerjaan wajib diisi", ErrValidation)
	}
	kind, iv, err := normalizeInterval(in.IntervalKind, in.IntervalValue)
	if err != nil {
		return nil, err
	}

	var dept string
	err = platformdb.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		q, qErr := s.q(tx)
		if qErr != nil {
			return qErr
		}
		before, getErr := q.GetPMSTaskTemplateByID(ctx, taskID)
		if getErr != nil {
			if errors.Is(getErr, sql.ErrNoRows) {
				return ErrNotFound
			}
			return getErr
		}
		et, etErr := q.GetEquipmentTypeByID(ctx, before.EquipmentTypeID)
		if etErr != nil {
			return etErr
		}
		dept = et.Department
		code, codeErr := normalizeTaskCode(in.Code, "")
		if codeErr != nil {
			return codeErr
		}
		row, updErr := q.UpdatePMSTaskTemplate(ctx, UpdatePMSTaskTemplateParams{
			ID:            taskID,
			Title:         title,
			Code:          code,
			IntervalKind:  kind,
			IntervalValue: iv,
			SortOrder:     before.SortOrder,
			IsAdvisory:    in.IsAdvisory,
			IsActive:      in.IsActive,
		})
		if updErr != nil {
			return updErr
		}
		return audit.Record(ctx, tx, audit.Entry{
			ActorUserID: &actor.UserID,
			ActorLabel:  actor.DisplayName,
			Action:      "pms_task_template.update",
			EntityType:  "pms_task_template",
			EntityID:    row.ID,
			OldValue:    mustJSON(map[string]any{"title": before.Title, "is_active": before.IsActive}),
			NewValue:    mustJSON(map[string]any{"title": row.Title, "is_active": row.IsActive, "interval_kind": kind}),
			Source:      "admin_ui",
		})
	})
	if err != nil {
		return nil, err
	}
	return s.TemplateCatalogAdmin(ctx, actor, dept)
}

func (s *Service) DeletePMSTaskTemplate(ctx context.Context, actor auth.Principal, taskID string) (*PMSTemplateCatalogDTO, error) {
	if err := s.requireAdmin(actor); err != nil {
		return nil, err
	}
	var dept string
	err := platformdb.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		q, qErr := s.q(tx)
		if qErr != nil {
			return qErr
		}
		before, getErr := q.GetPMSTaskTemplateByID(ctx, taskID)
		if getErr != nil {
			if errors.Is(getErr, sql.ErrNoRows) {
				return ErrNotFound
			}
			return getErr
		}
		et, etErr := q.GetEquipmentTypeByID(ctx, before.EquipmentTypeID)
		if etErr != nil {
			return etErr
		}
		dept = et.Department
		row, deactErr := q.DeactivatePMSTaskTemplate(ctx, taskID)
		if deactErr != nil {
			return deactErr
		}
		return audit.Record(ctx, tx, audit.Entry{
			ActorUserID: &actor.UserID,
			ActorLabel:  actor.DisplayName,
			Action:      "pms_task_template.deactivate",
			EntityType:  "pms_task_template",
			EntityID:    row.ID,
			OldValue:    mustJSON(map[string]any{"is_active": true}),
			NewValue:    mustJSON(map[string]any{"is_active": false}),
			Source:      "admin_ui",
		})
	})
	if err != nil {
		return nil, err
	}
	return s.TemplateCatalogAdmin(ctx, actor, dept)
}

func (s *Service) MovePMSTaskTemplate(ctx context.Context, actor auth.Principal, taskID string, direction int) (*PMSTemplateCatalogDTO, error) {
	if err := s.requireAdmin(actor); err != nil {
		return nil, err
	}
	if direction != -1 && direction != 1 {
		return nil, fmt.Errorf("%w: arah geser tidak valid", ErrValidation)
	}

	var dept string
	err := platformdb.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		q, qErr := s.q(tx)
		if qErr != nil {
			return qErr
		}
		cur, getErr := q.GetPMSTaskTemplateByID(ctx, taskID)
		if getErr != nil {
			if errors.Is(getErr, sql.ErrNoRows) {
				return ErrNotFound
			}
			return getErr
		}
		et, etErr := q.GetEquipmentTypeByID(ctx, cur.EquipmentTypeID)
		if etErr != nil {
			return etErr
		}
		dept = et.Department
		rows, listErr := q.ListTaskTemplatesByEquipmentTypeID(ctx, cur.EquipmentTypeID)
		if listErr != nil {
			return listErr
		}
		idx := -1
		for i, r := range rows {
			if r.ID == taskID {
				idx = i
				break
			}
		}
		if idx < 0 {
			return ErrNotFound
		}
		next := idx + direction
		if next < 0 || next >= len(rows) {
			return nil
		}
		other := rows[next]
		if _, err := q.UpdatePMSTaskTemplate(ctx, UpdatePMSTaskTemplateParams{
			ID: cur.ID, Title: cur.Title, Code: cur.Code,
			IntervalKind: cur.IntervalKind, IntervalValue: cur.IntervalValue,
			SortOrder: other.SortOrder, IsAdvisory: cur.IsAdvisory, IsActive: cur.IsActive,
		}); err != nil {
			return err
		}
		if _, err := q.UpdatePMSTaskTemplate(ctx, UpdatePMSTaskTemplateParams{
			ID: other.ID, Title: other.Title, Code: other.Code,
			IntervalKind: other.IntervalKind, IntervalValue: other.IntervalValue,
			SortOrder: cur.SortOrder, IsAdvisory: other.IsAdvisory, IsActive: other.IsActive,
		}); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{
			ActorUserID: &actor.UserID,
			ActorLabel:  actor.DisplayName,
			Action:      "pms_task_template.reorder",
			EntityType:  "pms_task_template",
			EntityID:    cur.ID,
			NewValue:    mustJSON(map[string]any{"direction": direction, "equipment_type_id": cur.EquipmentTypeID}),
			Source:      "admin_ui",
		})
	})
	if err != nil {
		return nil, err
	}
	return s.TemplateCatalogAdmin(ctx, actor, dept)
}
