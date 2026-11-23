package dailyreport

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"github.com/diuk-solution/best-fleet/internal/auth"
	platformdb "github.com/diuk-solution/best-fleet/internal/platform/db"
)

type VesselChecklistItemDTO struct {
	Code     string `json:"code"`
	Label    string `json:"label"`
	Order    int32  `json:"order"`
	IsActive bool   `json:"is_active"`
}

type SaveVesselChecklistInput struct {
	Items []VesselChecklistItemDTO `json:"items"`
}

// EnsureVesselChecklist seeds the default 10 items when a vessel has none yet.
func (s *Service) EnsureVesselChecklist(ctx context.Context, vesselID string) error {
	q, err := s.q(s.db)
	if err != nil {
		return err
	}
	if _, err := q.GetVesselExists(ctx, vesselID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("%w: kapal tidak ditemukan", ErrNotFound)
		}
		return err
	}
	n, err := q.CountVesselChecklistItems(ctx, vesselID)
	if err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	return platformdb.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		tq, err := s.q(tx)
		if err != nil {
			return err
		}
		// Re-check inside tx to avoid duplicate seed races.
		n, err := tq.CountVesselChecklistItems(ctx, vesselID)
		if err != nil {
			return err
		}
		if n > 0 {
			return nil
		}
		for _, def := range ChecklistItems {
			if _, err := tq.InsertVesselChecklistItem(ctx, InsertVesselChecklistItemParams{
				VesselID:  vesselID,
				Code:      def.Code,
				Label:     def.Label,
				SortOrder: int32(def.Order),
				IsActive:  true,
			}); err != nil {
				return fmt.Errorf("seed checklist %s: %w", def.Code, err)
			}
		}
		return nil
	})
}

func (s *Service) ListActiveChecklistForVessel(ctx context.Context, vesselID string) ([]ChecklistItemDef, error) {
	if err := s.EnsureVesselChecklist(ctx, vesselID); err != nil {
		return nil, err
	}
	q, err := s.q(s.db)
	if err != nil {
		return nil, err
	}
	rows, err := q.ListActiveVesselChecklistItems(ctx, vesselID)
	if err != nil {
		return nil, err
	}
	out := make([]ChecklistItemDef, 0, len(rows))
	for _, r := range rows {
		out = append(out, ChecklistItemDef{
			Code: r.Code, Label: r.Label, Order: int(r.SortOrder),
		})
	}
	return out, nil
}

func (s *Service) GetVesselChecklistAdmin(ctx context.Context, actor auth.Principal, vesselID string) ([]VesselChecklistItemDTO, error) {
	if actor.Role != auth.RoleAdmin {
		return nil, ErrForbidden
	}
	if err := s.EnsureVesselChecklist(ctx, vesselID); err != nil {
		return nil, err
	}
	q, err := s.q(s.db)
	if err != nil {
		return nil, err
	}
	rows, err := q.ListVesselChecklistItems(ctx, vesselID)
	if err != nil {
		return nil, err
	}
	out := make([]VesselChecklistItemDTO, 0, len(rows))
	for _, r := range rows {
		out = append(out, VesselChecklistItemDTO{
			Code: r.Code, Label: r.Label, Order: r.SortOrder, IsActive: r.IsActive,
		})
	}
	return out, nil
}

func (s *Service) SaveVesselChecklistAdmin(ctx context.Context, actor auth.Principal, vesselID string, in SaveVesselChecklistInput) ([]VesselChecklistItemDTO, error) {
	if actor.Role != auth.RoleAdmin {
		return nil, ErrForbidden
	}
	if _, err := s.qThenGetVessel(ctx, vesselID); err != nil {
		return nil, err
	}
	items, err := normalizeAdminChecklist(in.Items)
	if err != nil {
		return nil, err
	}
	err = platformdb.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		q, err := s.q(tx)
		if err != nil {
			return err
		}
		if err := q.DeleteVesselChecklistItems(ctx, vesselID); err != nil {
			return err
		}
		for _, it := range items {
			if _, err := q.InsertVesselChecklistItem(ctx, InsertVesselChecklistItemParams{
				VesselID:  vesselID,
				Code:      it.Code,
				Label:     it.Label,
				SortOrder: it.Order,
				IsActive:  it.IsActive,
			}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.GetVesselChecklistAdmin(ctx, actor, vesselID)
}

func (s *Service) qThenGetVessel(ctx context.Context, vesselID string) (GetVesselExistsRow, error) {
	q, err := s.q(s.db)
	if err != nil {
		return GetVesselExistsRow{}, err
	}
	row, err := q.GetVesselExists(ctx, vesselID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return GetVesselExistsRow{}, fmt.Errorf("%w: kapal tidak ditemukan", ErrNotFound)
		}
		return GetVesselExistsRow{}, err
	}
	return row, nil
}

func normalizeAdminChecklist(items []VesselChecklistItemDTO) ([]VesselChecklistItemDTO, error) {
	if len(items) == 0 {
		return nil, fmt.Errorf("%w: minimal satu item checklist", ErrValidation)
	}
	active := 0
	seen := map[string]bool{}
	out := make([]VesselChecklistItemDTO, 0, len(items))
	for i, it := range items {
		label := strings.TrimSpace(it.Label)
		if label == "" {
			return nil, fmt.Errorf("%w: label item ke-%d wajib diisi", ErrValidation, i+1)
		}
		code := strings.TrimSpace(strings.ToLower(it.Code))
		if code == "" {
			code = slugCode(label)
		}
		if !codePattern.MatchString(code) {
			return nil, fmt.Errorf("%w: kode item tidak valid (%s)", ErrValidation, code)
		}
		if seen[code] {
			return nil, fmt.Errorf("%w: kode item duplikat (%s)", ErrValidation, code)
		}
		seen[code] = true
		order := it.Order
		if order <= 0 {
			order = int32(i + 1)
		}
		if it.IsActive {
			active++
		}
		out = append(out, VesselChecklistItemDTO{
			Code: code, Label: label, Order: order, IsActive: it.IsActive,
		})
	}
	if active == 0 {
		return nil, fmt.Errorf("%w: minimal satu item harus aktif", ErrValidation)
	}
	return out, nil
}

var codePattern = regexp.MustCompile(`^[a-z0-9_]{1,64}$`)

func slugCode(label string) string {
	var b strings.Builder
	lastUnderscore := false
	for _, r := range strings.ToLower(label) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
			lastUnderscore = false
		case r == ' ' || r == '-' || r == '/' || r == '&':
			if b.Len() > 0 && !lastUnderscore {
				b.WriteByte('_')
				lastUnderscore = true
			}
		}
	}
	s := strings.Trim(b.String(), "_")
	if s == "" {
		s = "item"
	}
	if len(s) > 64 {
		s = s[:64]
	}
	return s
}
