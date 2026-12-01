package pms

import (
	"context"
	"fmt"

	"github.com/diuk-solution/best-fleet/internal/auth"
)

type PMSTemplateTaskDTO struct {
	ID             string  `json:"id"`
	Code           string  `json:"code"`
	Title          string  `json:"title"`
	IntervalKind   string  `json:"interval_kind"`
	IntervalValue  *int32  `json:"interval_value"`
	SortOrder      int32   `json:"sort_order"`
	IsAdvisory     bool    `json:"is_advisory"`
	IsActive       bool    `json:"is_active"`
}

type PMSTemplateCategoryDTO struct {
	ID    string               `json:"id"`
	Code  string               `json:"code"`
	Name  string               `json:"name"`
	Tasks []PMSTemplateTaskDTO `json:"tasks"`
}

type PMSTemplateCatalogDTO struct {
	Department string                   `json:"department"`
	Categories []PMSTemplateCategoryDTO `json:"categories"`
}

func (s *Service) TemplateCatalogAdmin(ctx context.Context, actor auth.Principal, department string) (*PMSTemplateCatalogDTO, error) {
	if actor.Role != auth.RoleAdmin {
		return nil, ErrForbidden
	}
	switch department {
	case DeptEngine, DeptDeck:
	default:
		return nil, fmt.Errorf("%w: pilih departemen Engine atau Deck", ErrValidation)
	}

	q, err := s.q(s.db)
	if err != nil {
		return nil, err
	}
	types, err := q.ListEquipmentTypesByDepartment(ctx, department)
	if err != nil {
		return nil, fmt.Errorf("list equipment types: %w", err)
	}
	rows, err := q.ListTaskTemplatesByDepartment(ctx, department)
	if err != nil {
		return nil, fmt.Errorf("list task templates: %w", err)
	}

	tasksByType := make(map[string][]PMSTemplateTaskDTO, len(types))
	for _, row := range rows {
		code := ""
		if row.Code.Valid {
			code = row.Code.String
		}
		var interval *int32
		if row.IntervalValue.Valid {
			v := row.IntervalValue.Int32
			interval = &v
		}
		tasksByType[row.EquipmentTypeID] = append(tasksByType[row.EquipmentTypeID], PMSTemplateTaskDTO{
			ID:            row.ID,
			Code:          code,
			Title:         row.Title,
			IntervalKind:  row.IntervalKind,
			IntervalValue: interval,
			SortOrder:     row.SortOrder,
			IsAdvisory:    row.IsAdvisory,
			IsActive:      row.IsActive,
		})
	}

	categories := make([]PMSTemplateCategoryDTO, 0, len(types))
	for _, t := range types {
		tasks := tasksByType[t.ID]
		if tasks == nil {
			tasks = []PMSTemplateTaskDTO{}
		}
		categories = append(categories, PMSTemplateCategoryDTO{
			ID:    t.ID,
			Code:  t.Code,
			Name:  t.Name,
			Tasks: tasks,
		})
	}

	return &PMSTemplateCatalogDTO{
		Department: department,
		Categories: categories,
	}, nil
}