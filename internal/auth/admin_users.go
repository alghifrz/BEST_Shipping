package auth

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/diuk-solution/best-fleet/internal/audit"
	platformdb "github.com/diuk-solution/best-fleet/internal/platform/db"
)

var (
	ErrValidation = errors.New("validation")
	ErrForbidden  = errors.New("forbidden")
	ErrNotFound   = errors.New("not found")
	ErrConflict   = errors.New("conflict")
)

type UserAdminDTO struct {
	ID          string   `json:"id"`
	Username    string   `json:"username"`
	DisplayName string   `json:"display_name"`
	Role        string   `json:"role"`
	IsActive    bool     `json:"is_active"`
	VesselIDs   []string `json:"vessel_ids"`
}

type CreateUserInput struct {
	Username    string   `json:"username"`
	Password    string   `json:"password"`
	DisplayName string   `json:"display_name"`
	Role        string   `json:"role"`
	IsActive    *bool    `json:"is_active"`
	VesselIDs   []string `json:"vessel_ids"`
}

type UpdateUserInput struct {
	DisplayName string   `json:"display_name"`
	Role        string   `json:"role"`
	IsActive    bool     `json:"is_active"`
	VesselIDs   []string `json:"vessel_ids"`
}

type ResetPasswordInput struct {
	Password string `json:"password"`
}

func (s *Service) ListUsersAdmin(ctx context.Context, actor Principal) ([]UserAdminDTO, error) {
	if actor.Role != RoleAdmin {
		return nil, ErrForbidden
	}
	q, err := s.q(s.db)
	if err != nil {
		return nil, err
	}
	rows, err := q.ListUsers(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]UserAdminDTO, 0, len(rows))
	for _, u := range rows {
		vessels, err := q.ListVesselIDsByUser(ctx, u.ID)
		if err != nil {
			return nil, err
		}
		out = append(out, UserAdminDTO{
			ID: u.ID, Username: u.Username, DisplayName: u.DisplayName,
			Role: u.Role, IsActive: u.IsActive, VesselIDs: vessels,
		})
	}
	return out, nil
}

func (s *Service) CreateUserAdmin(ctx context.Context, actor Principal, in CreateUserInput) (UserAdminDTO, error) {
	if actor.Role != RoleAdmin {
		return UserAdminDTO{}, ErrForbidden
	}
	username := strings.TrimSpace(strings.ToLower(in.Username))
	display := strings.TrimSpace(in.DisplayName)
	role := strings.TrimSpace(in.Role)
	if username == "" || display == "" {
		return UserAdminDTO{}, fmt.Errorf("%w: username dan nama wajib", ErrValidation)
	}
	if len(in.Password) < 6 {
		return UserAdminDTO{}, fmt.Errorf("%w: kata sandi minimal 6 karakter", ErrValidation)
	}
	if role != RoleAdmin && role != RoleKKM {
		return UserAdminDTO{}, fmt.Errorf("%w: peran tidak valid", ErrValidation)
	}
	if role == RoleKKM && len(in.VesselIDs) == 0 {
		return UserAdminDTO{}, fmt.Errorf("%w: KKM wajib punya minimal satu kapal", ErrValidation)
	}
	active := true
	if in.IsActive != nil {
		active = *in.IsActive
	}

	hash, err := hashPassword(in.Password)
	if err != nil {
		return UserAdminDTO{}, err
	}

	var created User
	err = platformdb.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		q, err := s.q(tx)
		if err != nil {
			return err
		}
		if _, err := q.GetUserByUsername(ctx, username); err == nil {
			return fmt.Errorf("%w: username sudah dipakai", ErrConflict)
		} else if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		u, err := q.InsertUser(ctx, InsertUserParams{
			Username: username, PasswordHash: hash, DisplayName: display,
			Role: role, IsActive: active,
		})
		if err != nil {
			return err
		}
		created = u
		for _, vid := range uniqueIDs(in.VesselIDs) {
			if err := q.AssignUserVessel(ctx, AssignUserVesselParams{UserID: u.ID, VesselID: vid}); err != nil {
				return err
			}
		}
		newVal, _ := json.Marshal(map[string]any{
			"username": username, "display_name": display, "role": role, "is_active": active,
			"vessel_ids": uniqueIDs(in.VesselIDs),
		})
		uid := actor.UserID
		return audit.Record(ctx, tx, audit.Entry{
			ActorUserID: &uid, ActorLabel: actor.Username,
			Action: "user.create", EntityType: "user", EntityID: u.ID,
			NewValue: newVal, Source: "api",
		})
	})
	if err != nil {
		return UserAdminDTO{}, err
	}
	return s.getUserAdmin(ctx, created.ID)
}

func (s *Service) UpdateUserAdmin(ctx context.Context, actor Principal, id string, in UpdateUserInput) (UserAdminDTO, error) {
	if actor.Role != RoleAdmin {
		return UserAdminDTO{}, ErrForbidden
	}
	display := strings.TrimSpace(in.DisplayName)
	role := strings.TrimSpace(in.Role)
	if display == "" {
		return UserAdminDTO{}, fmt.Errorf("%w: nama wajib", ErrValidation)
	}
	if role != RoleAdmin && role != RoleKKM {
		return UserAdminDTO{}, fmt.Errorf("%w: peran tidak valid", ErrValidation)
	}
	if role == RoleKKM && len(in.VesselIDs) == 0 {
		return UserAdminDTO{}, fmt.Errorf("%w: KKM wajib punya minimal satu kapal", ErrValidation)
	}
	if id == actor.UserID && !in.IsActive {
		return UserAdminDTO{}, fmt.Errorf("%w: tidak bisa menonaktifkan akun sendiri", ErrValidation)
	}

	err := platformdb.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		q, err := s.q(tx)
		if err != nil {
			return err
		}
		old, err := q.GetUserByID(ctx, id)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrNotFound
			}
			return err
		}
		if _, err := q.UpdateUserProfile(ctx, UpdateUserProfileParams{
			ID: id, DisplayName: display, Role: role, IsActive: in.IsActive,
		}); err != nil {
			return err
		}
		if err := q.DeleteUserVessels(ctx, id); err != nil {
			return err
		}
		for _, vid := range uniqueIDs(in.VesselIDs) {
			if err := q.AssignUserVessel(ctx, AssignUserVesselParams{UserID: id, VesselID: vid}); err != nil {
				return err
			}
		}
		oldVal, _ := json.Marshal(map[string]any{
			"display_name": old.DisplayName, "role": old.Role, "is_active": old.IsActive,
		})
		newVal, _ := json.Marshal(map[string]any{
			"display_name": display, "role": role, "is_active": in.IsActive,
			"vessel_ids": uniqueIDs(in.VesselIDs),
		})
		uid := actor.UserID
		return audit.Record(ctx, tx, audit.Entry{
			ActorUserID: &uid, ActorLabel: actor.Username,
			Action: "user.update", EntityType: "user", EntityID: id,
			OldValue: oldVal, NewValue: newVal, Source: "api",
		})
	})
	if err != nil {
		return UserAdminDTO{}, err
	}
	return s.getUserAdmin(ctx, id)
}

func (s *Service) ResetPasswordAdmin(ctx context.Context, actor Principal, id string, in ResetPasswordInput) error {
	if actor.Role != RoleAdmin {
		return ErrForbidden
	}
	if len(in.Password) < 6 {
		return fmt.Errorf("%w: kata sandi minimal 6 karakter", ErrValidation)
	}
	hash, err := hashPassword(in.Password)
	if err != nil {
		return err
	}
	return platformdb.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		q, err := s.q(tx)
		if err != nil {
			return err
		}
		if _, err := q.GetUserByID(ctx, id); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrNotFound
			}
			return err
		}
		if _, err := q.UpdateUserPassword(ctx, UpdateUserPasswordParams{ID: id, PasswordHash: hash}); err != nil {
			return err
		}
		uid := actor.UserID
		return audit.Record(ctx, tx, audit.Entry{
			ActorUserID: &uid, ActorLabel: actor.Username,
			Action: "user.reset_password", EntityType: "user", EntityID: id,
			NewValue: json.RawMessage(`{"reset":true}`), Source: "api",
		})
	})
}

func (s *Service) getUserAdmin(ctx context.Context, id string) (UserAdminDTO, error) {
	q, err := s.q(s.db)
	if err != nil {
		return UserAdminDTO{}, err
	}
	u, err := q.GetUserByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return UserAdminDTO{}, ErrNotFound
		}
		return UserAdminDTO{}, err
	}
	vessels, err := q.ListVesselIDsByUser(ctx, u.ID)
	if err != nil {
		return UserAdminDTO{}, err
	}
	return UserAdminDTO{
		ID: u.ID, Username: u.Username, DisplayName: u.DisplayName,
		Role: u.Role, IsActive: u.IsActive, VesselIDs: vessels,
	}, nil
}

func uniqueIDs(ids []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	return out
}
