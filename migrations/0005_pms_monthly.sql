-- +goose Up
CREATE TABLE pms_task_templates (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    code text NOT NULL,
    title text NOT NULL,
    sort_order int NOT NULL DEFAULT 0,
    is_active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT pms_task_templates_code_key UNIQUE (code)
);

CREATE TABLE pms_checklists (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    vessel_id uuid NOT NULL REFERENCES vessels (id),
    period text NOT NULL,
    status text NOT NULL DEFAULT 'created',
    created_at timestamptz NOT NULL DEFAULT now(),
    submitted_at timestamptz,
    submitted_by uuid REFERENCES users (id),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT pms_checklists_vessel_period_key UNIQUE (vessel_id, period),
    CONSTRAINT pms_checklists_period_check CHECK (period ~ '^[0-9]{4}-[0-9]{2}$'),
    CONSTRAINT pms_checklists_status_check CHECK (status IN ('created', 'partial', 'submitted'))
);

CREATE INDEX pms_checklists_period_idx ON pms_checklists (period);

CREATE TABLE pms_checklist_items (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    checklist_id uuid NOT NULL REFERENCES pms_checklists (id) ON DELETE CASCADE,
    template_code text NOT NULL,
    title text NOT NULL,
    sort_order int NOT NULL DEFAULT 0,
    status text NOT NULL DEFAULT 'pending',
    done_on date,
    notes text NOT NULL DEFAULT '',
    CONSTRAINT pms_checklist_items_checklist_code_key UNIQUE (checklist_id, template_code),
    CONSTRAINT pms_checklist_items_status_check CHECK (status IN ('pending', 'done'))
);

CREATE INDEX pms_checklist_items_checklist_id_idx ON pms_checklist_items (checklist_id);

CREATE TABLE notifications (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    recipient_user_id uuid NOT NULL REFERENCES users (id),
    kind text NOT NULL,
    title text NOT NULL,
    body text NOT NULL DEFAULT '',
    period text NOT NULL,
    ref_type text NOT NULL DEFAULT '',
    ref_id uuid,
    is_read boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT notifications_recipient_kind_period_key UNIQUE (recipient_user_id, kind, period)
);

CREATE INDEX notifications_recipient_idx ON notifications (recipient_user_id, created_at DESC);

-- +goose Down
DROP TABLE IF EXISTS notifications;
DROP TABLE IF EXISTS pms_checklist_items;
DROP TABLE IF EXISTS pms_checklists;
DROP TABLE IF EXISTS pms_task_templates;
