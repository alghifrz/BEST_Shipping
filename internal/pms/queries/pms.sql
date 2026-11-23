-- name: UpsertTaskTemplate :one
INSERT INTO pms_task_templates (code, title, sort_order, is_active, department)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (code) DO UPDATE SET
    title = EXCLUDED.title,
    sort_order = EXCLUDED.sort_order,
    is_active = EXCLUDED.is_active,
    department = EXCLUDED.department,
    updated_at = now()
RETURNING *;

-- name: DeactivateAllTaskTemplates :exec
UPDATE pms_task_templates
SET is_active = false, updated_at = now()
WHERE is_active = true;

-- name: ListActiveTaskTemplates :many
SELECT *
FROM pms_task_templates
WHERE is_active = true
ORDER BY sort_order, code;

-- name: ListActiveKKMVesselAssignments :many
SELECT
    u.id AS user_id,
    u.username,
    u.display_name,
    uv.vessel_id,
    v.name AS vessel_name
FROM users u
JOIN user_vessels uv ON uv.user_id = u.id
JOIN vessels v ON v.id = uv.vessel_id
WHERE u.role = 'kkm'
  AND u.is_active = true
  AND v.is_active = true
ORDER BY u.username, v.name;

-- name: GetChecklistByVesselPeriodDept :one
SELECT *
FROM pms_checklists
WHERE vessel_id = $1 AND period = $2 AND department = $3;

-- name: InsertChecklist :one
INSERT INTO pms_checklists (vessel_id, period, status, department)
VALUES ($1, $2, 'created', $3)
ON CONFLICT (vessel_id, period, department) DO NOTHING
RETURNING *;

-- name: GetChecklistByID :one
SELECT
    c.id, c.vessel_id, c.period, c.department, c.status, c.created_at, c.submitted_at, c.submitted_by, c.updated_at,
    c.rh_me_p, c.rh_me_s, c.rh_ae_1, c.rh_ae_2, c.rh_ae_3, c.rh_synced_from, c.rh_synced_at,
    v.name AS vessel_name
FROM pms_checklists c
JOIN vessels v ON v.id = c.vessel_id
WHERE c.id = $1;

-- name: GetLatestDailyRHForPeriod :one
-- RH kumulatif terakhir dari Daily Report dalam rentang [from_date, to_date).
SELECT
    report_date,
    rh_me_p, rh_me_s, rh_ae_1, rh_ae_2, rh_ae_3
FROM daily_reports
WHERE vessel_id = $1
  AND report_date >= sqlc.arg(from_date)
  AND report_date < sqlc.arg(to_date)
  AND (
      rh_me_p IS NOT NULL
      OR rh_me_s IS NOT NULL
      OR rh_ae_1 IS NOT NULL
      OR rh_ae_2 IS NOT NULL
      OR rh_ae_3 IS NOT NULL
  )
ORDER BY report_date DESC
LIMIT 1;

-- name: UpdateChecklistRunningHours :one
UPDATE pms_checklists SET
    rh_me_p = $2,
    rh_me_s = $3,
    rh_ae_1 = $4,
    rh_ae_2 = $5,
    rh_ae_3 = $6,
    rh_synced_from = $7,
    rh_synced_at = now(),
    updated_at = now()
WHERE id = $1
  AND department = 'engine'
RETURNING *;

-- name: InsertChecklistItem :one
INSERT INTO pms_checklist_items (
    checklist_id, template_code, title, sort_order, status, notes
) VALUES ($1, $2, $3, $4, 'pending', '')
ON CONFLICT (checklist_id, template_code) DO NOTHING
RETURNING *;

-- name: DeleteInactiveChecklistItems :exec
DELETE FROM pms_checklist_items i
USING pms_checklists c
WHERE i.checklist_id = c.id
  AND c.id = $1
  AND c.status <> 'submitted'
  AND NOT EXISTS (
      SELECT 1 FROM vessel_pms_task_items t
      WHERE t.vessel_id = c.vessel_id
        AND t.code = i.template_code
        AND t.is_active = true
        AND t.department = c.department
  );

-- name: ListChecklistItems :many
SELECT *
FROM pms_checklist_items
WHERE checklist_id = $1
ORDER BY sort_order, template_code;

-- name: UpdateChecklistItem :one
UPDATE pms_checklist_items SET
    status = $2,
    done_on = $3,
    notes = $4
WHERE id = $1 AND checklist_id = $5
RETURNING *;

-- name: UpdateChecklistStatus :one
UPDATE pms_checklists SET
    status = $2,
    submitted_at = $3,
    submitted_by = $4,
    updated_at = now()
WHERE id = $1
RETURNING *;

-- name: ListChecklistsByPeriod :many
SELECT
    c.id, c.vessel_id, c.period, c.department, c.status, c.created_at, c.submitted_at, c.updated_at,
    v.name AS vessel_name,
    (
        SELECT COUNT(*)::int FROM pms_checklist_items i WHERE i.checklist_id = c.id
    ) AS item_count,
    (
        SELECT COUNT(*)::int FROM pms_checklist_items i WHERE i.checklist_id = c.id AND i.status = 'done'
    ) AS done_count
FROM pms_checklists c
JOIN vessels v ON v.id = c.vessel_id
WHERE c.period = $1
ORDER BY v.name, c.department;

-- name: ListActiveVesselsForPMS :many
SELECT id, name
FROM vessels
WHERE is_active = true
ORDER BY name;

-- name: ListChecklistsByYear :many
SELECT
    c.id, c.vessel_id, c.period, c.department, c.status,
    v.name AS vessel_name,
    (
        SELECT COUNT(*)::int FROM pms_checklist_items i WHERE i.checklist_id = c.id
    ) AS item_count,
    (
        SELECT COUNT(*)::int FROM pms_checklist_items i WHERE i.checklist_id = c.id AND i.status = 'done'
    ) AS done_count
FROM pms_checklists c
JOIN vessels v ON v.id = c.vessel_id
WHERE left(c.period, 4) = sqlc.arg(year)
ORDER BY v.name, c.department, c.period;

-- name: ListChecklistsByVessel :many
SELECT
    c.id, c.vessel_id, c.period, c.department, c.status, c.created_at, c.submitted_at, c.updated_at,
    v.name AS vessel_name,
    (
        SELECT COUNT(*)::int FROM pms_checklist_items i WHERE i.checklist_id = c.id
    ) AS item_count,
    (
        SELECT COUNT(*)::int FROM pms_checklist_items i WHERE i.checklist_id = c.id AND i.status = 'done'
    ) AS done_count
FROM pms_checklists c
JOIN vessels v ON v.id = c.vessel_id
WHERE c.vessel_id = $1
ORDER BY c.period DESC, c.department
LIMIT $2;

-- name: UpsertPMSNotification :one
INSERT INTO notifications (
    recipient_user_id, kind, title, body, period, department, ref_type, ref_id, is_read
) VALUES (
    $1, 'pms_monthly', $2, $3, $4, $5, 'pms_checklist', $6, false
)
ON CONFLICT (recipient_user_id, kind, period, department) DO UPDATE SET
    title = EXCLUDED.title,
    body = EXCLUDED.body,
    ref_id = EXCLUDED.ref_id
RETURNING *;

-- name: UpsertPMSReminder :one
INSERT INTO notifications (
    recipient_user_id, kind, title, body, period, department, ref_type, ref_id, is_read
) VALUES (
    $1, 'pms_reminder', $2, $3, $4, $5, 'pms_checklist', $6, false
)
ON CONFLICT (recipient_user_id, kind, period, department) DO UPDATE SET
    title = EXCLUDED.title,
    body = EXCLUDED.body,
    ref_id = EXCLUDED.ref_id
RETURNING *;

-- name: UpsertDailyMissingReminder :one
-- department menyimpan vessel_id agar unik per kapal (UNIQUE recipient+kind+period+department).
INSERT INTO notifications (
    recipient_user_id, kind, title, body, period, department, ref_type, ref_id, is_read
) VALUES (
    $1, 'daily_missing', $2, $3, $4, $5, 'daily_report', NULL, false
)
ON CONFLICT (recipient_user_id, kind, period, department) DO UPDATE SET
    title = EXCLUDED.title,
    body = EXCLUDED.body
RETURNING *;

-- name: MarkDailyMissingRead :exec
UPDATE notifications SET is_read = true
WHERE kind = 'daily_missing'
  AND period = $1
  AND department = $2
  AND is_read = false;

-- name: DailyReportExistsOnDate :one
SELECT EXISTS(
    SELECT 1 FROM daily_reports
    WHERE vessel_id = $1 AND report_date = $2
)::bool;

-- name: ListOpenChecklistsByVesselPeriod :many
SELECT
    c.id, c.vessel_id, c.period, c.department, c.status,
    v.name AS vessel_name
FROM pms_checklists c
JOIN vessels v ON v.id = c.vessel_id
WHERE c.vessel_id = $1
  AND c.period = $2
  AND c.status <> 'submitted'
ORDER BY c.department;

-- name: ListNotificationsByUser :many
SELECT *
FROM notifications
WHERE recipient_user_id = $1
ORDER BY created_at DESC
LIMIT $2;

-- name: GetNotificationByID :one
SELECT *
FROM notifications
WHERE id = $1;

-- name: MarkNotificationRead :one
UPDATE notifications SET is_read = true
WHERE id = $1 AND recipient_user_id = $2
RETURNING *;

-- name: CountUnreadNotifications :one
SELECT COUNT(*)::int
FROM notifications
WHERE recipient_user_id = $1 AND is_read = false;

-- name: CountVesselPMSTasks :one
SELECT COUNT(*)::int
FROM vessel_pms_task_items
WHERE vessel_id = $1;

-- name: ListVesselPMSTasks :many
SELECT *
FROM vessel_pms_task_items
WHERE vessel_id = $1
ORDER BY department, sort_order, code;

-- name: ListActiveVesselPMSTasksByDept :many
SELECT *
FROM vessel_pms_task_items
WHERE vessel_id = $1 AND department = $2 AND is_active = true
ORDER BY sort_order, code;

-- name: InsertVesselPMSTask :one
INSERT INTO vessel_pms_task_items (
    vessel_id, code, title, department, sort_order, is_active
) VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: DeleteVesselPMSTasks :exec
DELETE FROM vessel_pms_task_items
WHERE vessel_id = $1;

-- name: GetVesselForPMS :one
SELECT id, name
FROM vessels
WHERE id = $1;
