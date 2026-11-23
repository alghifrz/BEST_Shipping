-- name: InsertVessel :one
INSERT INTO vessels (name, is_active)
VALUES ($1, $2)
ON CONFLICT (name) DO UPDATE SET
    is_active = EXCLUDED.is_active,
    updated_at = now()
RETURNING id, name, is_active, created_at, updated_at;

-- name: GetVesselByName :one
SELECT id, name, is_active, created_at, updated_at
FROM vessels
WHERE name = $1;

-- name: GetVesselByID :one
SELECT id, name, is_active, created_at, updated_at
FROM vessels
WHERE id = $1;

-- name: ListActiveVessels :many
SELECT id, name, is_active, created_at, updated_at
FROM vessels
WHERE is_active = true
ORDER BY name;

-- name: ListAllVessels :many
SELECT id, name, is_active, created_at, updated_at
FROM vessels
ORDER BY name;

-- name: UpdateVessel :one
UPDATE vessels SET
    name = $2,
    is_active = $3,
    updated_at = now()
WHERE id = $1
RETURNING id, name, is_active, created_at, updated_at;

-- name: AssignUserVessel :exec
INSERT INTO user_vessels (user_id, vessel_id)
VALUES ($1, $2)
ON CONFLICT DO NOTHING;
