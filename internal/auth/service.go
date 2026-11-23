package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/diuk-solution/best-fleet/internal/audit"
	platformdb "github.com/diuk-solution/best-fleet/internal/platform/db"
)

const (
	RoleAdmin = "admin"
	RoleKKM   = "kkm"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInactiveUser       = errors.New("inactive user")
	ErrUnauthorized       = errors.New("unauthorized")
)

// Principal is the authenticated user exposed to handlers and UI.
type Principal struct {
	UserID      string   `json:"id"`
	Username    string   `json:"username"`
	DisplayName string   `json:"display_name"`
	Role        string   `json:"role"`
	VesselIDs   []string `json:"vessel_ids"`
}

type Service struct {
	db         *sql.DB
	sessionTTL time.Duration
}

func NewService(db *sql.DB, sessionTTL time.Duration) *Service {
	return &Service{db: db, sessionTTL: sessionTTL}
}

func (s *Service) q(tx platformdb.DBTX) (*Queries, error) {
	aq, ok := tx.(DBTX)
	if !ok {
		return nil, fmt.Errorf("unsupported db handle")
	}
	return New(aq), nil
}

// EnsureUser returns an existing user by username or creates one (idempotent seed).
func (s *Service) EnsureUser(ctx context.Context, username, password, displayName, role string, active bool) (User, error) {
	q, err := s.q(s.db)
	if err != nil {
		return User{}, err
	}
	existing, err := q.GetUserByUsername(ctx, username)
	if err == nil {
		return existing, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return User{}, fmt.Errorf("get user: %w", err)
	}

	hash, err := hashPassword(password)
	if err != nil {
		return User{}, fmt.Errorf("hash password: %w", err)
	}
	var created User
	err = platformdb.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		tq, err := s.q(tx)
		if err != nil {
			return err
		}
		u, err := tq.InsertUser(ctx, InsertUserParams{
			Username:     username,
			PasswordHash: hash,
			DisplayName:  displayName,
			Role:         role,
			IsActive:     active,
		})
		if err != nil {
			return fmt.Errorf("insert user: %w", err)
		}
		created = u
		newVal, _ := json.Marshal(map[string]any{
			"username":     u.Username,
			"display_name": u.DisplayName,
			"role":         u.Role,
			"is_active":    u.IsActive,
		})
		return audit.Record(ctx, tx, audit.Entry{
			ActorLabel: "seed",
			Action:     "user.create",
			EntityType: "user",
			EntityID:   u.ID,
			NewValue:   newVal,
			Source:     "seed",
		})
	})
	if err != nil {
		return User{}, err
	}
	return created, nil
}

// Login verifies credentials and returns a raw session token for the cookie.
func (s *Service) Login(ctx context.Context, username, password string) (token string, principal Principal, err error) {
	q, err := s.q(s.db)
	if err != nil {
		return "", Principal{}, err
	}
	user, err := q.GetUserByUsername(ctx, username)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", Principal{}, ErrInvalidCredentials
		}
		return "", Principal{}, fmt.Errorf("get user: %w", err)
	}
	if !user.IsActive {
		return "", Principal{}, ErrInactiveUser
	}
	if !checkPassword(user.PasswordHash, password) {
		return "", Principal{}, ErrInvalidCredentials
	}

	raw, err := newSessionToken()
	if err != nil {
		return "", Principal{}, err
	}
	expires := time.Now().UTC().Add(s.sessionTTL)
	if _, err := q.InsertSession(ctx, InsertSessionParams{
		UserID:    user.ID,
		TokenHash: hashToken(raw),
		ExpiresAt: expires,
	}); err != nil {
		return "", Principal{}, fmt.Errorf("insert session: %w", err)
	}

	vessels, err := q.ListVesselIDsByUser(ctx, user.ID)
	if err != nil {
		return "", Principal{}, fmt.Errorf("list vessels: %w", err)
	}
	return raw, Principal{
		UserID:      user.ID,
		Username:    user.Username,
		DisplayName: user.DisplayName,
		Role:        user.Role,
		VesselIDs:   vessels,
	}, nil
}

// Logout deletes the session identified by the raw cookie token.
func (s *Service) Logout(ctx context.Context, rawToken string) error {
	if rawToken == "" {
		return nil
	}
	q, err := s.q(s.db)
	if err != nil {
		return err
	}
	if err := q.DeleteSessionByTokenHash(ctx, hashToken(rawToken)); err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}

// PrincipalFromToken loads the user for a valid, non-expired session token.
func (s *Service) PrincipalFromToken(ctx context.Context, rawToken string) (Principal, error) {
	if rawToken == "" {
		return Principal{}, ErrUnauthorized
	}
	q, err := s.q(s.db)
	if err != nil {
		return Principal{}, err
	}
	row, err := q.GetSessionByTokenHash(ctx, hashToken(rawToken))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Principal{}, ErrUnauthorized
		}
		return Principal{}, fmt.Errorf("get session: %w", err)
	}
	if time.Now().UTC().After(row.ExpiresAt) {
		_ = q.DeleteSessionByTokenHash(ctx, row.TokenHash)
		return Principal{}, ErrUnauthorized
	}
	if !row.IsActive {
		return Principal{}, ErrInactiveUser
	}
	vessels, err := q.ListVesselIDsByUser(ctx, row.UserID)
	if err != nil {
		return Principal{}, fmt.Errorf("list vessels: %w", err)
	}
	return Principal{
		UserID:      row.UserID,
		Username:    row.Username,
		DisplayName: row.DisplayName,
		Role:        row.Role,
		VesselIDs:   vessels,
	}, nil
}

func newSessionToken() (string, error) {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("generate token: %w", err)
	}
	return hex.EncodeToString(b[:]), nil
}

func hashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
