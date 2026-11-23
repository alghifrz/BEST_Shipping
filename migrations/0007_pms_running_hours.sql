-- +goose Up
-- Running hours pada checklist PMS Engine, diisi dari Daily Report (bukan centang tugas).
ALTER TABLE pms_checklists
    ADD COLUMN rh_me_p numeric(12, 1),
    ADD COLUMN rh_me_s numeric(12, 1),
    ADD COLUMN rh_ae_1 numeric(12, 1),
    ADD COLUMN rh_ae_2 numeric(12, 1),
    ADD COLUMN rh_ae_3 numeric(12, 1),
    ADD COLUMN rh_synced_from date,
    ADD COLUMN rh_synced_at timestamptz;

-- +goose Down
ALTER TABLE pms_checklists
    DROP COLUMN IF EXISTS rh_me_p,
    DROP COLUMN IF EXISTS rh_me_s,
    DROP COLUMN IF EXISTS rh_ae_1,
    DROP COLUMN IF EXISTS rh_ae_2,
    DROP COLUMN IF EXISTS rh_ae_3,
    DROP COLUMN IF EXISTS rh_synced_from,
    DROP COLUMN IF EXISTS rh_synced_at;
