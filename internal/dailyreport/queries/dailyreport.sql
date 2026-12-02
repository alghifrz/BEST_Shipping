-- name: GetDailyReportByVesselDate :one
SELECT *
FROM daily_reports
WHERE vessel_id = $1 AND report_date = $2;

-- name: GetDailyReportByID :one
SELECT
    r.id, r.vessel_id, r.report_date, r.inspector_name, r.check_time, r.barge_name,
    r.operational_status, r.status_me, r.status_ae, r.status_steering, r.remarks,
    r.rh_me_p, r.rh_me_s, r.rh_ae_1, r.rh_ae_2, r.rh_ae_3,
    r.submitted_by, r.submitted_at, r.updated_at,
    v.name AS vessel_name
FROM daily_reports r
JOIN vessels v ON v.id = r.vessel_id
WHERE r.id = $1;

-- name: InsertDailyReport :one
INSERT INTO daily_reports (
    vessel_id, report_date, inspector_name, check_time, barge_name,
    operational_status, status_me, status_ae, status_steering, remarks,
    rh_me_p, rh_me_s, rh_ae_1, rh_ae_2, rh_ae_3,
    submitted_by, submitted_at, updated_at
) VALUES (
    $1, $2, $3, $4, $5,
    $6, $7, $8, $9, $10,
    $11, $12, $13, $14, $15,
    $16, now(), now()
)
RETURNING *;

-- name: UpdateDailyReport :one
UPDATE daily_reports SET
    inspector_name = $2,
    check_time = $3,
    barge_name = $4,
    operational_status = $5,
    status_me = $6,
    status_ae = $7,
    status_steering = $8,
    remarks = $9,
    rh_me_p = $10,
    rh_me_s = $11,
    rh_ae_1 = $12,
    rh_ae_2 = $13,
    rh_ae_3 = $14,
    submitted_by = $15,
    submitted_at = now(),
    updated_at = now()
WHERE id = $1
RETURNING *;

-- name: DeleteDailyReportItems :exec
DELETE FROM daily_report_items WHERE daily_report_id = $1;

-- name: InsertDailyReportItem :one
INSERT INTO daily_report_items (
    daily_report_id, item_code, item_label, value, remarks, sort_order
) VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: ListDailyReportItems :many
SELECT *
FROM daily_report_items
WHERE daily_report_id = $1
ORDER BY sort_order, item_code;

-- name: ListDailyReportsByVessel :many
SELECT
    r.id, r.vessel_id, r.report_date, r.inspector_name, r.operational_status,
    r.submitted_at, r.updated_at, v.name AS vessel_name
FROM daily_reports r
JOIN vessels v ON v.id = r.vessel_id
WHERE r.vessel_id = $1
ORDER BY r.report_date DESC, r.submitted_at DESC
LIMIT $2;

-- name: ListDailyReportsAdmin :many
SELECT
    r.id, r.vessel_id, r.report_date, r.inspector_name, r.operational_status,
    r.submitted_at, r.updated_at, v.name AS vessel_name
FROM daily_reports r
JOIN vessels v ON v.id = r.vessel_id
WHERE r.report_date >= @from_date
  AND r.report_date <= @to_date
  AND (
    sqlc.narg('vessel_id')::uuid IS NULL
    OR r.vessel_id = sqlc.narg('vessel_id')
  )
  AND (
    sqlc.narg('operational_status')::text IS NULL
    OR r.operational_status = sqlc.narg('operational_status')
  )
ORDER BY r.report_date DESC, v.name
LIMIT @row_limit;

-- name: ListActiveVessels :many
SELECT id, name, is_active, created_at, updated_at
FROM vessels
WHERE is_active = true
ORDER BY name;

-- name: ListVesselIDsReportedOnDate :many
SELECT vessel_id
FROM daily_reports
WHERE report_date = $1;

-- name: GetPreviousDailyRH :one
SELECT report_date, rh_me_p, rh_me_s, rh_ae_1, rh_ae_2, rh_ae_3
FROM daily_reports
WHERE vessel_id = $1 AND report_date < $2
ORDER BY report_date DESC
LIMIT 1;

-- name: GetLatestDailyRH :one
SELECT report_date, rh_me_p, rh_me_s, rh_ae_1, rh_ae_2, rh_ae_3
FROM daily_reports
WHERE vessel_id = $1
  AND (
    rh_me_p IS NOT NULL OR rh_me_s IS NOT NULL
    OR rh_ae_1 IS NOT NULL OR rh_ae_2 IS NOT NULL OR rh_ae_3 IS NOT NULL
  )
ORDER BY report_date DESC
LIMIT 1;

-- name: ListDailyRHByVesselDateRange :many
SELECT
    report_date,
    rh_me_p, rh_me_s, rh_ae_1, rh_ae_2, rh_ae_3
FROM daily_reports
WHERE vessel_id = $1
  AND report_date >= $2
  AND report_date <= $3
ORDER BY report_date;

-- name: CountVesselChecklistItems :one
SELECT COUNT(*)::int
FROM vessel_daily_checklist_items
WHERE vessel_id = $1;

-- name: ListVesselChecklistItems :many
SELECT *
FROM vessel_daily_checklist_items
WHERE vessel_id = $1
ORDER BY sort_order, code;

-- name: ListActiveVesselChecklistItems :many
SELECT *
FROM vessel_daily_checklist_items
WHERE vessel_id = $1 AND is_active = true
ORDER BY sort_order, code;

-- name: InsertVesselChecklistItem :one
INSERT INTO vessel_daily_checklist_items (
    vessel_id, code, label, sort_order, is_active
) VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: DeleteVesselChecklistItems :exec
DELETE FROM vessel_daily_checklist_items
WHERE vessel_id = $1;

-- name: CountVesselRHFields :one
SELECT COUNT(*)::int
FROM vessel_daily_rh_fields
WHERE vessel_id = $1;

-- name: ListVesselRHFields :many
SELECT *
FROM vessel_daily_rh_fields
WHERE vessel_id = $1
ORDER BY sort_order, field_key;

-- name: ListActiveVesselRHFields :many
SELECT *
FROM vessel_daily_rh_fields
WHERE vessel_id = $1 AND is_active = true
ORDER BY sort_order, field_key;

-- name: InsertVesselRHField :one
INSERT INTO vessel_daily_rh_fields (
    vessel_id, field_key, label, sort_order, is_active
) VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: DeleteVesselRHFields :exec
DELETE FROM vessel_daily_rh_fields
WHERE vessel_id = $1;

-- name: GetVesselExists :one
SELECT id, name
FROM vessels
WHERE id = $1;

-- name: InsertDailyReportPhoto :one
INSERT INTO daily_report_photos (
    daily_report_id, storage_key, original_name, content_type, size_bytes
) VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: ListDailyReportPhotos :many
SELECT *
FROM daily_report_photos
WHERE daily_report_id = $1
ORDER BY created_at, id;

-- name: GetDailyReportPhoto :one
SELECT *
FROM daily_report_photos
WHERE id = $1;

-- name: DeleteDailyReportPhoto :exec
DELETE FROM daily_report_photos
WHERE id = $1 AND daily_report_id = $2;
