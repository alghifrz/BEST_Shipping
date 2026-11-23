-- +goose Up
CREATE TABLE vessel_daily_checklist_items (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    vessel_id uuid NOT NULL REFERENCES vessels (id) ON DELETE CASCADE,
    code text NOT NULL,
    label text NOT NULL,
    sort_order int NOT NULL DEFAULT 0,
    is_active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT vessel_daily_checklist_items_vessel_code_key UNIQUE (vessel_id, code),
    CONSTRAINT vessel_daily_checklist_items_code_check CHECK (code ~ '^[a-z0-9_]{1,64}$'),
    CONSTRAINT vessel_daily_checklist_items_label_check CHECK (char_length(trim(label)) > 0)
);

CREATE INDEX vessel_daily_checklist_items_vessel_idx
    ON vessel_daily_checklist_items (vessel_id, sort_order, code);

-- +goose Down
DROP TABLE IF EXISTS vessel_daily_checklist_items;
