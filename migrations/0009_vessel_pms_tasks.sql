-- +goose Up
CREATE TABLE vessel_pms_task_items (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    vessel_id uuid NOT NULL REFERENCES vessels (id) ON DELETE CASCADE,
    code text NOT NULL,
    title text NOT NULL,
    department text NOT NULL,
    sort_order int NOT NULL DEFAULT 0,
    is_active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT vessel_pms_task_items_vessel_code_key UNIQUE (vessel_id, code),
    CONSTRAINT vessel_pms_task_items_department_check CHECK (department IN ('engine', 'deck')),
    CONSTRAINT vessel_pms_task_items_code_check CHECK (code ~ '^[a-z0-9_]{1,64}$'),
    CONSTRAINT vessel_pms_task_items_title_check CHECK (char_length(trim(title)) > 0)
);

CREATE INDEX vessel_pms_task_items_vessel_idx
    ON vessel_pms_task_items (vessel_id, department, sort_order, code);

-- +goose Down
DROP TABLE IF EXISTS vessel_pms_task_items;
