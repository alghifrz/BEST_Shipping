-- name: GetUserByUsername :one
SELECT id, username, password_hash, display_name, role, is_active, created_at, updated_at
FROM users
WHERE username = $1;

-- name: GetUserByID :one
SELECT id, username, password_hash, display_name, role, is_active, created_at, updated_at
FROM users
WHERE id = $1;

-- name: InsertUser :one
INSERT INTO users (username, password_hash, display_name, role, is_active)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, username, password_hash, display_name, role, is_active, created_at, updated_at;

-- name: InsertSession :one
INSERT INTO sessions (user_id, token_hash, expires_at)
VALUES ($1, $2, $3)
RETURNING id, user_id, token_hash, expires_at, created_at;

-- name: GetSessionByTokenHash :one
SELECT s.id, s.user_id, s.token_hash, s.expires_at, s.created_at,
       u.username, u.display_name, u.role, u.is_active
FROM sessions s
JOIN users u ON u.id = s.user_id
WHERE s.token_hash = $1;

-- name: DeleteSessionByTokenHash :exec
DELETE FROM sessions WHERE token_hash = $1;

-- name: DeleteExpiredSessions :exec
DELETE FROM sessions WHERE expires_at <= $1;

-- name: ListVesselIDsByUser :many
SELECT vessel_id FROM user_vessels WHERE user_id = $1;

-- name: ListUsers :many
SELECT id, username, password_hash, display_name, role, is_active, created_at, updated_at
FROM users
ORDER BY role, username;

-- name: UpdateUserProfile :one
UPDATE users SET
    display_name = $2,
    role = $3,
    is_active = $4,
    updated_at = now()
WHERE id = $1
RETURNING id, username, password_hash, display_name, role, is_active, created_at, updated_at;

-- name: UpdateUserPassword :one
UPDATE users SET
    password_hash = $2,
    updated_at = now()
WHERE id = $1
RETURNING id, username, password_hash, display_name, role, is_active, created_at, updated_at;

-- name: DeleteUserVessels :exec
DELETE FROM user_vessels WHERE user_id = $1;

-- name: AssignUserVessel :exec
INSERT INTO user_vessels (user_id, vessel_id)
VALUES ($1, $2)
ON CONFLICT DO NOTHING;

