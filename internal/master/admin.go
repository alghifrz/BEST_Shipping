package master

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/diuk-solution/best-fleet/internal/auth"
)

var (
	ErrValidation = errors.New("validation")
	ErrForbidden  = errors.New("forbidden")
	ErrNotFound   = errors.New("not found")
	ErrConflict   = errors.New("conflict")
)

type VesselAdminDTO struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	IsActive bool   `json:"is_active"`
}

type UpsertVesselInput struct {
	Name     string `json:"name"`
	IsActive bool   `json:"is_active"`
}

func (s *Service) ListVesselsAdmin(ctx context.Context, actor auth.Principal) ([]VesselAdminDTO, error) {
	if actor.Role != auth.RoleAdmin {
		return nil, ErrForbidden
	}
	q, err := s.q(s.db)
	if err != nil {
		return nil, err
	}
	rows, err := q.ListAllVessels(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]VesselAdminDTO, 0, len(rows))
	for _, v := range rows {
		out = append(out, VesselAdminDTO{ID: v.ID, Name: v.Name, IsActive: v.IsActive})
	}
	return out, nil
}

func (s *Service) CreateVesselAdmin(ctx context.Context, actor auth.Principal, in UpsertVesselInput) (VesselAdminDTO, error) {
	if actor.Role != auth.RoleAdmin {
		return VesselAdminDTO{}, ErrForbidden
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return VesselAdminDTO{}, fmt.Errorf("%w: nama kapal wajib", ErrValidation)
	}
	q, err := s.q(s.db)
	if err != nil {
		return VesselAdminDTO{}, err
	}
	if _, err := q.GetVesselByName(ctx, name); err == nil {
		return VesselAdminDTO{}, fmt.Errorf("%w: nama kapal sudah ada", ErrConflict)
	} else if !errors.Is(err, sql.ErrNoRows) {
		return VesselAdminDTO{}, err
	}
	v, err := q.InsertVessel(ctx, InsertVesselParams{Name: name, IsActive: in.IsActive})
	if err != nil {
		return VesselAdminDTO{}, err
	}
	return VesselAdminDTO{ID: v.ID, Name: v.Name, IsActive: v.IsActive}, nil
}

func (s *Service) UpdateVesselAdmin(ctx context.Context, actor auth.Principal, id string, in UpsertVesselInput) (VesselAdminDTO, error) {
	if actor.Role != auth.RoleAdmin {
		return VesselAdminDTO{}, ErrForbidden
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return VesselAdminDTO{}, fmt.Errorf("%w: nama kapal wajib", ErrValidation)
	}
	q, err := s.q(s.db)
	if err != nil {
		return VesselAdminDTO{}, err
	}
	if existing, err := q.GetVesselByName(ctx, name); err == nil && existing.ID != id {
		return VesselAdminDTO{}, fmt.Errorf("%w: nama kapal sudah ada", ErrConflict)
	} else if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return VesselAdminDTO{}, err
	}
	v, err := q.UpdateVessel(ctx, UpdateVesselParams{ID: id, Name: name, IsActive: in.IsActive})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return VesselAdminDTO{}, ErrNotFound
		}
		return VesselAdminDTO{}, err
	}
	return VesselAdminDTO{ID: v.ID, Name: v.Name, IsActive: v.IsActive}, nil
}
