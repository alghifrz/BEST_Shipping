-- +goose Up
CREATE TABLE vessel_daily_rh_fields (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    vessel_id uuid NOT NULL REFERENCES vessels (id) ON DELETE CASCADE,
    field_key text NOT NULL,
    label text NOT NULL,
    sort_order int NOT NULL DEFAULT 0,
    is_active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT vessel_daily_rh_fields_vessel_key UNIQUE (vessel_id, field_key),
    CONSTRAINT vessel_daily_rh_fields_key_check CHECK (
        field_key IN ('rh_me_p', 'rh_me_s', 'rh_ae_1', 'rh_ae_2', 'rh_ae_3')
    ),
    CONSTRAINT vessel_daily_rh_fields_label_check CHECK (char_length(trim(label)) > 0)
);

CREATE INDEX vessel_daily_rh_fields_vessel_idx
    ON vessel_daily_rh_fields (vessel_id, sort_order, field_key);

-- +goose Down
DROP TABLE IF EXISTS vessel_daily_rh_fields;