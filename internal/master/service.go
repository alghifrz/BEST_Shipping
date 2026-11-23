package master

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/diuk-solution/best-fleet/internal/auth"
	platformdb "github.com/diuk-solution/best-fleet/internal/platform/db"
)

// Service owns vessels and user–vessel assignments.
type Service struct {
	db *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{db: db}
}

func (s *Service) q(tx platformdb.DBTX) (*Queries, error) {
	mq, ok := tx.(DBTX)
	if !ok {
		return nil, fmt.Errorf("unsupported db handle")
	}
	return New(mq), nil
}

// UpsertVessel creates or reactivates a vessel by unique name (dummy seed data).
func (s *Service) UpsertVessel(ctx context.Context, name string, active bool) (Vessel, error) {
	q, err := s.q(s.db)
	if err != nil {
		return Vessel{}, err
	}
	v, err := q.InsertVessel(ctx, InsertVesselParams{Name: name, IsActive: active})
	if err != nil {
		return Vessel{}, fmt.Errorf("upsert vessel: %w", err)
	}
	return v, nil
}

// AssignUserVessel links a KKM user to a vessel (idempotent).
func (s *Service) AssignUserVessel(ctx context.Context, userID, vesselID string) error {
	q, err := s.q(s.db)
	if err != nil {
		return err
	}
	if err := q.AssignUserVessel(ctx, AssignUserVesselParams{UserID: userID, VesselID: vesselID}); err != nil {
		return fmt.Errorf("assign user vessel: %w", err)
	}
	return nil
}

type VesselDTO struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// ListForPrincipal returns vessels the actor may see (all for admin, assigned for KKM).
func (s *Service) ListForPrincipal(ctx context.Context, actor auth.Principal) ([]VesselDTO, error) {
	q, err := s.q(s.db)
	if err != nil {
		return nil, err
	}
	if actor.Role == auth.RoleAdmin {
		rows, err := q.ListActiveVessels(ctx)
		if err != nil {
			return nil, err
		}
		out := make([]VesselDTO, 0, len(rows))
		for _, v := range rows {
			out = append(out, VesselDTO{ID: v.ID, Name: v.Name})
		}
		return out, nil
	}
	out := make([]VesselDTO, 0, len(actor.VesselIDs))
	for _, id := range actor.VesselIDs {
		v, err := q.GetVesselByID(ctx, id)
		if err != nil {
			if err == sql.ErrNoRows {
				continue
			}
			return nil, err
		}
		if v.IsActive {
			out = append(out, VesselDTO{ID: v.ID, Name: v.Name})
		}
	}
	return out, nil
}
