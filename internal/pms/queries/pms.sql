-- name: UpsertTaskTemplate :one
INSERT INTO pms_monthly_task_templates (code, title, sort_order, is_active, department)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (code) DO UPDATE SET
    title = EXCLUDED.title,
    sort_order = EXCLUDED.sort_order,
    is_active = EXCLUDED.is_active,
    department = EXCLUDED.department,
    updated_at = now()
RETURNING *;

-- name: DeactivateAllTaskTemplates :exec
UPDATE pms_monthly_task_templates
SET is_active = false, updated_at = now()
WHERE is_active = true;

-- name: ListActiveTaskTemplates :many
SELECT *
FROM pms_monthly_task_templates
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

-- —— PMS Engine (ADR-0012) ——

-- name: UpsertEquipmentType :one
INSERT INTO pms_equipment_types (code, name)
VALUES ($1, $2)
ON CONFLICT (code) DO UPDATE SET
    name = EXCLUDED.name
RETURNING *;

-- name: GetEquipmentTypeByCode :one
SELECT *
FROM pms_equipment_types
WHERE code = $1;

-- name: ListEquipmentTypes :many
SELECT *
FROM pms_equipment_types
ORDER BY code;

-- name: DeactivateEngineTaskTemplatesByType :exec
UPDATE pms_task_templates
SET is_active = false, updated_at = now()
WHERE equipment_type_id = $1 AND is_active = true;

-- name: InsertEngineTaskTemplate :one
INSERT INTO pms_task_templates (
    equipment_type_id, title, interval_kind, interval_value,
    sort_order, is_advisory, is_active
) VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: ListActiveEngineTaskTemplates :many
SELECT *
FROM pms_task_templates
WHERE is_active = true
ORDER BY equipment_type_id, sort_order, title;

-- name: ListActiveEngineTaskTemplatesByType :many
SELECT *
FROM pms_task_templates
WHERE equipment_type_id = $1 AND is_active = true
ORDER BY sort_order, title;

-- name: CountActiveEngineTaskTemplatesByTypeCode :many
SELECT et.code AS equipment_type_code,
       COUNT(*) FILTER (WHERE NOT t.is_advisory)::int AS task_count,
       COUNT(*) FILTER (WHERE t.is_advisory)::int AS advisory_count
FROM pms_equipment_types et
LEFT JOIN pms_task_templates t
  ON t.equipment_type_id = et.id AND t.is_active = true
GROUP BY et.code
ORDER BY et.code;

-- name: InsertVesselEquipment :one
INSERT INTO vessel_equipment (
    vessel_id, equipment_type_id, label, position,
    is_active, rh_source_equipment_id
) VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: UpdateVesselEquipmentRHSource :one
UPDATE vessel_equipment
SET rh_source_equipment_id = $2, updated_at = now()
WHERE id = $1
RETURNING *;

-- name: ListVesselEquipment :many
SELECT ve.*
FROM vessel_equipment ve
JOIN pms_equipment_types et ON et.id = ve.equipment_type_id
WHERE ve.vessel_id = $1
  AND et.department = 'engine'
ORDER BY ve.label;

-- name: ListActiveVesselEquipment :many
SELECT ve.*
FROM vessel_equipment ve
JOIN pms_equipment_types et ON et.id = ve.equipment_type_id
WHERE ve.vessel_id = $1
  AND ve.is_active = true
  AND et.department = 'engine'
ORDER BY ve.label;

-- name: CountActiveNonAdvisoryTasksForVessel :one
SELECT COUNT(*)::int
FROM vessel_equipment ve
JOIN pms_task_templates t ON t.equipment_type_id = ve.equipment_type_id
JOIN pms_equipment_types et ON et.id = ve.equipment_type_id
WHERE ve.vessel_id = $1
  AND ve.is_active = true
  AND t.is_active = true
  AND t.is_advisory = false
  AND et.department = 'engine';

-- name: GetVesselEquipmentByID :one
SELECT *
FROM vessel_equipment
WHERE id = $1;

-- name: InsertPMSExecution :one
INSERT INTO pms_executions (
    vessel_equipment_id, task_template_id, done_on,
    rh_at_done, note, done_by_user_id
) VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: VoidPMSExecution :one
UPDATE pms_executions
SET voided_at = now()
WHERE id = $1 AND voided_at IS NULL
RETURNING *;

-- name: GetLatestActiveExecution :one
SELECT *
FROM pms_executions
WHERE vessel_equipment_id = $1
  AND task_template_id = $2
  AND voided_at IS NULL
ORDER BY done_on DESC, created_at DESC
LIMIT 1;

-- name: GetEngineTaskTemplateByID :one
SELECT *
FROM pms_task_templates
WHERE id = $1;

-- name: DeactivateVesselEquipment :one
UPDATE vessel_equipment
SET is_active = false, updated_at = now()
WHERE id = $1
RETURNING *;

-- name: ActivateVesselEquipment :one
UPDATE vessel_equipment
SET is_active = true, updated_at = now()
WHERE id = $1
RETURNING *;

-- name: CountVesselEquipment :one
SELECT COUNT(*)::int
FROM vessel_equipment ve
JOIN pms_equipment_types et ON et.id = ve.equipment_type_id
WHERE ve.vessel_id = $1
  AND et.department = 'engine';

-- —— PMS Deck ——

-- name: UpsertDeckEquipmentType :one
INSERT INTO pms_equipment_types (code, name, department)
VALUES ($1, $2, 'deck')
ON CONFLICT (code) DO UPDATE SET
    name = EXCLUDED.name,
    department = 'deck'
RETURNING *;

-- name: DeactivateDeckTaskTemplates :exec
UPDATE pms_task_templates t
SET is_active = false, updated_at = now()
FROM pms_equipment_types et
WHERE et.id = t.equipment_type_id
  AND et.department = 'deck'
  AND t.is_active = true;

-- name: UpsertDeckTaskTemplate :one
INSERT INTO pms_task_templates (
    code, equipment_type_id, title, interval_kind, interval_value,
    sort_order, is_advisory, is_active
) VALUES ($1, $2, $3, $4, $5, $6, false, true)
ON CONFLICT (code) DO UPDATE SET
    equipment_type_id = EXCLUDED.equipment_type_id,
    title = EXCLUDED.title,
    interval_kind = EXCLUDED.interval_kind,
    interval_value = EXCLUDED.interval_value,
    sort_order = EXCLUDED.sort_order,
    is_advisory = false,
    is_active = true,
    updated_at = now()
RETURNING *;

-- name: UpsertDeckVesselEquipment :one
INSERT INTO vessel_equipment (
    vessel_id, equipment_type_id, label, position, is_active, rh_source_equipment_id
) VALUES ($1, $2, $3, NULL, true, NULL)
ON CONFLICT (vessel_id, label) DO UPDATE SET
    equipment_type_id = EXCLUDED.equipment_type_id,
    is_active = true,
    updated_at = now()
RETURNING *;

-- name: DeactivateDeckVesselEquipment :exec
UPDATE vessel_equipment ve
SET is_active = false, updated_at = now()
FROM pms_equipment_types et
WHERE et.id = ve.equipment_type_id
  AND et.department = 'deck'
  AND ve.is_active = true;

-- name: ListDeckVesselEquipment :many
SELECT ve.*
FROM vessel_equipment ve
JOIN pms_equipment_types et ON et.id = ve.equipment_type_id
WHERE ve.vessel_id = $1
  AND et.department = 'deck'
  AND ve.is_active = true
ORDER BY et.code;

-- name: ListEquipmentTypesByDepartment :many
SELECT *
FROM pms_equipment_types
WHERE department = $1
ORDER BY name, code;

-- name: ListTaskTemplatesByDepartment :many
SELECT
    t.id,
    t.equipment_type_id,
    et.code AS equipment_type_code,
    et.name AS equipment_type_name,
    t.title,
    t.code,
    t.interval_kind,
    t.interval_value,
    t.sort_order,
    t.is_advisory,
    t.is_active
FROM pms_task_templates t
JOIN pms_equipment_types et ON et.id = t.equipment_type_id
WHERE et.department = $1
ORDER BY et.name, t.sort_order, t.title;

-- name: GetEquipmentTypeByID :one
SELECT *
FROM pms_equipment_types
WHERE id = $1;

-- name: InsertEquipmentTypeDept :one
INSERT INTO pms_equipment_types (code, name, department)
VALUES ($1, $2, $3)
RETURNING *;

-- name: UpdateEquipmentTypeName :one
UPDATE pms_equipment_types
SET name = $2
WHERE id = $1
RETURNING *;

-- name: GetPMSTaskTemplateByID :one
SELECT *
FROM pms_task_templates
WHERE id = $1;

-- name: ListTaskTemplatesByEquipmentTypeID :many
SELECT *
FROM pms_task_templates
WHERE equipment_type_id = $1
ORDER BY sort_order, title;

-- name: MaxTaskSortOrder :one
SELECT COALESCE(MAX(sort_order), 0)::int AS max_order
FROM pms_task_templates
WHERE equipment_type_id = $1;

-- name: InsertPMSTaskTemplate :one
INSERT INTO pms_task_templates (
    equipment_type_id, title, code, interval_kind, interval_value,
    sort_order, is_advisory, is_active
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: UpdatePMSTaskTemplate :one
UPDATE pms_task_templates
SET title = $2,
    code = $3,
    interval_kind = $4,
    interval_value = $5,
    sort_order = $6,
    is_advisory = $7,
    is_active = $8,
    updated_at = now()
WHERE id = $1
RETURNING *;

-- name: DeactivatePMSTaskTemplate :one
UPDATE pms_task_templates
SET is_active = false, updated_at = now()
WHERE id = $1
RETURNING *;

-- name: ListDeckCategoryAssignment :many
SELECT
    et.id AS equipment_type_id,
    et.code AS equipment_type_code,
    et.name AS equipment_type_name,
    ve.id AS vessel_equipment_id,
    COALESCE(ve.is_active, false)::bool AS enabled
FROM pms_equipment_types et
LEFT JOIN LATERAL (
    SELECT id, is_active
    FROM vessel_equipment
    WHERE vessel_id = $1 AND equipment_type_id = et.id
    ORDER BY is_active DESC, created_at ASC
    LIMIT 1
) ve ON true
WHERE et.department = 'deck'
ORDER BY et.name, et.code;

-- name: ListEngineVesselEquipmentAdmin :many
SELECT
    ve.id AS vessel_equipment_id,
    ve.label AS vessel_label,
    ve.position,
    ve.is_active AS enabled,
    et.id AS equipment_type_id,
    et.code AS equipment_type_code,
    et.name AS equipment_type_name
FROM vessel_equipment ve
JOIN pms_equipment_types et ON et.id = ve.equipment_type_id
WHERE ve.vessel_id = $1
  AND et.department = 'engine'
ORDER BY ve.label;

-- name: GetVesselEquipmentByVesselAndType :one
SELECT *
FROM vessel_equipment
WHERE vessel_id = $1
  AND equipment_type_id = $2
ORDER BY is_active DESC, created_at ASC
LIMIT 1;

-- name: ListPMSExecutionsByVessel :many
SELECT
    e.vessel_equipment_id,
    e.task_template_id,
    e.done_on,
    e.rh_at_done
FROM pms_executions e
JOIN vessel_equipment ve ON ve.id = e.vessel_equipment_id
WHERE ve.vessel_id = $1
  AND e.voided_at IS NULL
ORDER BY e.done_on, e.created_at;

-- name: ListPMSExecutionsInRange :many
SELECT
    e.id,
    e.vessel_equipment_id,
    e.task_template_id,
    e.done_on,
    ve.label AS vessel_equipment_label,
    t.title AS task_title,
    et.department
FROM pms_executions e
JOIN vessel_equipment ve ON ve.id = e.vessel_equipment_id
JOIN pms_task_templates t ON t.id = e.task_template_id
JOIN pms_equipment_types et ON et.id = t.equipment_type_id
WHERE ve.vessel_id = $1
  AND e.voided_at IS NULL
  AND e.done_on >= sqlc.arg(from_date)::date
  AND e.done_on <= sqlc.arg(to_date)::date
ORDER BY e.done_on DESC, t.title;
