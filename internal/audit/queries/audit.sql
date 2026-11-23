-- name: InsertAuditLog :one
INSERT INTO audit_log (
    actor_user_id,
    actor_label,
    action,
    entity_type,
    entity_id,
    old_value,
    new_value,
    source
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8
)
RETURNING
    id,
    occurred_at,
    actor_user_id,
    actor_label,
    action,
    entity_type,
    entity_id,
    old_value,
    new_value,
    source;

-- name: ListAuditLogByEntity :many
SELECT
    id,
    occurred_at,
    actor_user_id,
    actor_label,
    action,
    entity_type,
    entity_id,
    old_value,
    new_value,
    source
FROM audit_log
WHERE entity_type = $1
  AND entity_id = $2
ORDER BY occurred_at DESC;
