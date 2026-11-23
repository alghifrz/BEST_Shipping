package pms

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

type VesselPMSTaskDTO struct {
	Code       string `json:"code"`
	Title      string `json:"title"`
	Department string `json:"department"`
	Order      int32  `json:"order"`
	IsActive   bool   `json:"is_active"`
}

type SaveVesselPMSTasksInput struct {
	Items []VesselPMSTaskDTO `json:"items"`
}

func (s *Service) EnsureVesselPMSTasks(ctx context.Context, vesselID string) error {
	q, err := s.q(s.db)
	if err != nil {
		return err
	}
	if _, err := q.GetVesselForPMS(ctx, vesselID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("%w: kapal tidak ditemukan", ErrNotFound)
		}
		return err
	}
	n, err := q.CountVesselPMSTasks(ctx, vesselID)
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
		n, err := tq.CountVesselPMSTasks(ctx, vesselID)
		if err != nil {
			return err
		}
		if n > 0 {
			return nil
		}
		for _, t := range DefaultMonthlyTemplates {
			if _, err := tq.InsertVesselPMSTask(ctx, InsertVesselPMSTaskParams{
				VesselID: vesselID, Code: t.Code, Title: t.Title,
				Department: t.Department, SortOrder: t.Order, IsActive: true,
			}); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Service) activeTasksForVesselDept(ctx context.Context, vesselID, dept string) ([]VesselPMSTaskDTO, error) {
	if err := s.EnsureVesselPMSTasks(ctx, vesselID); err != nil {
		return nil, err
	}
	q, err := s.q(s.db)
	if err != nil {
		return nil, err
	}
	rows, err := q.ListActiveVesselPMSTasksByDept(ctx, ListActiveVesselPMSTasksByDeptParams{
		VesselID: vesselID, Department: dept,
	})
	if err != nil {
		return nil, err
	}
	out := make([]VesselPMSTaskDTO, 0, len(rows))
	for _, r := range rows {
		out = append(out, VesselPMSTaskDTO{
			Code: r.Code, Title: r.Title, Department: r.Department,
			Order: r.SortOrder, IsActive: r.IsActive,
		})
	}
	return out, nil
}

func (s *Service) GetVesselPMSTasksAdmin(ctx context.Context, actor auth.Principal, vesselID string) ([]VesselPMSTaskDTO, error) {
	if actor.Role != auth.RoleAdmin {
		return nil, ErrForbidden
	}
	if err := s.EnsureVesselPMSTasks(ctx, vesselID); err != nil {
		return nil, err
	}
	q, err := s.q(s.db)
	if err != nil {
		return nil, err
	}
	rows, err := q.ListVesselPMSTasks(ctx, vesselID)
	if err != nil {
		return nil, err
	}
	out := make([]VesselPMSTaskDTO, 0, len(rows))
	for _, r := range rows {
		out = append(out, VesselPMSTaskDTO{
			Code: r.Code, Title: r.Title, Department: r.Department,
			Order: r.SortOrder, IsActive: r.IsActive,
		})
	}
	return out, nil
}

func (s *Service) SaveVesselPMSTasksAdmin(ctx context.Context, actor auth.Principal, vesselID string, in SaveVesselPMSTasksInput) ([]VesselPMSTaskDTO, error) {
	if actor.Role != auth.RoleAdmin {
		return nil, ErrForbidden
	}
	if _, err := s.qThenVessel(ctx, vesselID); err != nil {
		return nil, err
	}
	items, err := normalizeVesselPMSTasks(in.Items)
	if err != nil {
		return nil, err
	}
	err = platformdb.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		q, err := s.q(tx)
		if err != nil {
			return err
		}
		if err := q.DeleteVesselPMSTasks(ctx, vesselID); err != nil {
			return err
		}
		for _, it := range items {
			if _, err := q.InsertVesselPMSTask(ctx, InsertVesselPMSTaskParams{
				VesselID: vesselID, Code: it.Code, Title: it.Title,
				Department: it.Department, SortOrder: it.Order, IsActive: it.IsActive,
			}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.GetVesselPMSTasksAdmin(ctx, actor, vesselID)
}

func (s *Service) qThenVessel(ctx context.Context, vesselID string) (GetVesselForPMSRow, error) {
	q, err := s.q(s.db)
	if err != nil {
		return GetVesselForPMSRow{}, err
	}
	row, err := q.GetVesselForPMS(ctx, vesselID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return GetVesselForPMSRow{}, fmt.Errorf("%w: kapal tidak ditemukan", ErrNotFound)
		}
		return GetVesselForPMSRow{}, err
	}
	return row, nil
}

func normalizeVesselPMSTasks(items []VesselPMSTaskDTO) ([]VesselPMSTaskDTO, error) {
	if len(items) == 0 {
		return nil, fmt.Errorf("%w: minimal satu item PMS", ErrValidation)
	}
	activeEngine, activeDeck := 0, 0
	seen := map[string]bool{}
	out := make([]VesselPMSTaskDTO, 0, len(items))
	for i, it := range items {
		title := strings.TrimSpace(it.Title)
		if title == "" {
			return nil, fmt.Errorf("%w: judul item ke-%d wajib", ErrValidation, i+1)
		}
		dept := strings.TrimSpace(it.Department)
		if dept != DeptEngine && dept != DeptDeck {
			return nil, fmt.Errorf("%w: department item ke-%d harus engine/deck", ErrValidation, i+1)
		}
		code := strings.TrimSpace(strings.ToLower(it.Code))
		if code == "" {
			code = slugPMSCode(dept, title)
		}
		if !pmsCodePattern.MatchString(code) {
			return nil, fmt.Errorf("%w: kode tidak valid (%s)", ErrValidation, code)
		}
		if seen[code] {
			return nil, fmt.Errorf("%w: kode duplikat (%s)", ErrValidation, code)
		}
		seen[code] = true
		order := it.Order
		if order <= 0 {
			order = int32(i + 1)
		}
		if it.IsActive {
			if dept == DeptEngine {
				activeEngine++
			} else {
				activeDeck++
			}
		}
		out = append(out, VesselPMSTaskDTO{
			Code: code, Title: title, Department: dept, Order: order, IsActive: it.IsActive,
		})
	}
	if activeEngine == 0 && activeDeck == 0 {
		return nil, fmt.Errorf("%w: minimal satu item aktif", ErrValidation)
	}
	return out, nil
}

var pmsCodePattern = regexp.MustCompile(`^[a-z0-9_]{1,64}$`)

func slugPMSCode(dept, title string) string {
	var b strings.Builder
	b.WriteString(dept)
	b.WriteByte('_')
	last := true
	for _, r := range strings.ToLower(title) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
			last = false
		default:
			if !last {
				b.WriteByte('_')
				last = true
			}
		}
	}
	s := strings.Trim(b.String(), "_")
	if len(s) > 64 {
		s = s[:64]
	}
	return s
}
