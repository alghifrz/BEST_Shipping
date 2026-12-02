package dailyreport

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/diuk-solution/best-fleet/internal/auth"
	platformdb "github.com/diuk-solution/best-fleet/internal/platform/db"
)

// RHFieldDefs are the fixed daily-report columns configurable per vessel (label, order, active).
var RHFieldDefs = []struct {
	Key   string
	Label string
	Order int
}{
	{Key: "rh_me_p", Label: "ME/P", Order: 1},
	{Key: "rh_me_s", Label: "ME/S", Order: 2},
	{Key: "rh_ae_1", Label: "AE No.1", Order: 3},
	{Key: "rh_ae_2", Label: "AE No.2", Order: 4},
	{Key: "rh_ae_3", Label: "AE No.3", Order: 5},
}

var allowedRHKeys = func() map[string]bool {
	m := make(map[string]bool, len(RHFieldDefs))
	for _, d := range RHFieldDefs {
		m[d.Key] = true
	}
	return m
}()

type RHFieldItemDTO struct {
	FieldKey string `json:"field_key"`
	Label    string `json:"label"`
	Order    int32  `json:"order"`
	IsActive bool   `json:"is_active"`
}

type RHFieldMeta struct {
	FieldKey string `json:"field_key"`
	Label    string `json:"label"`
	Order    int    `json:"order"`
}

type SaveVesselRHFieldsInput struct {
	Items []RHFieldItemDTO `json:"items"`
}

func (s *Service) EnsureVesselRHFields(ctx context.Context, vesselID string) error {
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
	n, err := q.CountVesselRHFields(ctx, vesselID)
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
		n, err := tq.CountVesselRHFields(ctx, vesselID)
		if err != nil {
			return err
		}
		if n > 0 {
			return nil
		}
		for _, def := range RHFieldDefs {
			if _, err := tq.InsertVesselRHField(ctx, InsertVesselRHFieldParams{
				VesselID:  vesselID,
				FieldKey:  def.Key,
				Label:     def.Label,
				SortOrder: int32(def.Order),
				IsActive:  def.Key != "rh_ae_3",
			}); err != nil {
				return fmt.Errorf("seed rh field %s: %w", def.Key, err)
			}
		}
		return nil
	})
}

func (s *Service) ListActiveRHFieldsForVessel(ctx context.Context, vesselID string) ([]RHFieldMeta, error) {
	if err := s.EnsureVesselRHFields(ctx, vesselID); err != nil {
		return nil, err
	}
	q, err := s.q(s.db)
	if err != nil {
		return nil, err
	}
	rows, err := q.ListActiveVesselRHFields(ctx, vesselID)
	if err != nil {
		return nil, err
	}
	out := make([]RHFieldMeta, 0, len(rows))
	for _, r := range rows {
		out = append(out, RHFieldMeta{
			FieldKey: r.FieldKey, Label: r.Label, Order: int(r.SortOrder),
		})
	}
	return out, nil
}

func (s *Service) GetVesselRHFieldsAdmin(ctx context.Context, actor auth.Principal, vesselID string) ([]RHFieldItemDTO, error) {
	if actor.Role != auth.RoleAdmin {
		return nil, ErrForbidden
	}
	if err := s.EnsureVesselRHFields(ctx, vesselID); err != nil {
		return nil, err
	}
	q, err := s.q(s.db)
	if err != nil {
		return nil, err
	}
	rows, err := q.ListVesselRHFields(ctx, vesselID)
	if err != nil {
		return nil, err
	}
	out := make([]RHFieldItemDTO, 0, len(rows))
	for _, r := range rows {
		out = append(out, RHFieldItemDTO{
			FieldKey: r.FieldKey, Label: r.Label, Order: r.SortOrder, IsActive: r.IsActive,
		})
	}
	return out, nil
}

func (s *Service) SaveVesselRHFieldsAdmin(ctx context.Context, actor auth.Principal, vesselID string, in SaveVesselRHFieldsInput) ([]RHFieldItemDTO, error) {
	if actor.Role != auth.RoleAdmin {
		return nil, ErrForbidden
	}
	if _, err := s.qThenGetVessel(ctx, vesselID); err != nil {
		return nil, err
	}
	items, err := normalizeAdminRHFields(in.Items)
	if err != nil {
		return nil, err
	}
	err = platformdb.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		q, err := s.q(tx)
		if err != nil {
			return err
		}
		if err := q.DeleteVesselRHFields(ctx, vesselID); err != nil {
			return err
		}
		for _, it := range items {
			if _, err := q.InsertVesselRHField(ctx, InsertVesselRHFieldParams{
				VesselID:  vesselID,
				FieldKey:  it.FieldKey,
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
	return s.GetVesselRHFieldsAdmin(ctx, actor, vesselID)
}

func normalizeAdminRHFields(items []RHFieldItemDTO) ([]RHFieldItemDTO, error) {
	if len(items) == 0 {
		return nil, fmt.Errorf("%w: daftar field RH wajib diisi", ErrValidation)
	}
	active := 0
	seen := map[string]bool{}
	out := make([]RHFieldItemDTO, 0, len(items))
	for i, it := range items {
		key := strings.TrimSpace(it.FieldKey)
		if !allowedRHKeys[key] {
			return nil, fmt.Errorf("%w: field RH tidak dikenal (%s)", ErrValidation, key)
		}
		if seen[key] {
			return nil, fmt.Errorf("%w: field RH duplikat (%s)", ErrValidation, key)
		}
		seen[key] = true
		label := strings.TrimSpace(it.Label)
		if label == "" {
			return nil, fmt.Errorf("%w: label field RH ke-%d wajib diisi", ErrValidation, i+1)
		}
		order := it.Order
		if order <= 0 {
			order = int32(i + 1)
		}
		if it.IsActive {
			active++
		}
		out = append(out, RHFieldItemDTO{
			FieldKey: key, Label: label, Order: order, IsActive: it.IsActive,
		})
	}
	for _, def := range RHFieldDefs {
		if !seen[def.Key] {
			return nil, fmt.Errorf("%w: field %s wajib ada", ErrValidation, def.Key)
		}
	}
	if active == 0 {
		return nil, fmt.Errorf("%w: minimal satu field RH harus aktif", ErrValidation)
	}
	return out, nil
}
