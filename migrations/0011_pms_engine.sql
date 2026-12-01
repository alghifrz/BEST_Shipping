-- +goose Up
-- Rename monthly checklist templates so pms_task_templates can mean Engine templates (ADR-0012).
ALTER TABLE pms_task_templates RENAME TO pms_monthly_task_templates;
ALTER TABLE pms_monthly_task_templates RENAME CONSTRAINT pms_task_templates_pkey TO pms_monthly_task_templates_pkey;
ALTER TABLE pms_monthly_task_templates RENAME CONSTRAINT pms_task_templates_code_key TO pms_monthly_task_templates_code_key;
ALTER TABLE pms_monthly_task_templates RENAME CONSTRAINT pms_task_templates_department_check TO pms_monthly_task_templates_department_check;

CREATE TABLE pms_equipment_types (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    code text NOT NULL,
    name text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT pms_equipment_types_code_key UNIQUE (code),
    CONSTRAINT pms_equipment_types_code_check CHECK (code IN (
        'MAIN_ENGINE', 'GEAR_BOX', 'AUX_ENGINE', 'STEERING_GEAR', 'PUMP', 'OWS', 'TANK'
    ))
);

CREATE TABLE pms_task_templates (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    equipment_type_id uuid NOT NULL REFERENCES pms_equipment_types (id),
    title text NOT NULL,
    interval_kind text NOT NULL,
    interval_value int,
    sort_order int NOT NULL DEFAULT 0,
    is_advisory boolean NOT NULL DEFAULT false,
    is_active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT pms_task_templates_title_check CHECK (char_length(trim(title)) > 0),
    CONSTRAINT pms_task_templates_interval_kind_check CHECK (interval_kind IN (
        'DAILY', 'WEEKLY', 'MONTHLY', 'MONTHS', 'HOURS'
    )),
    CONSTRAINT pms_task_templates_interval_value_check CHECK (
        (interval_kind IN ('DAILY', 'WEEKLY', 'MONTHLY') AND interval_value IS NULL)
        OR (interval_kind IN ('MONTHS', 'HOURS') AND interval_value IS NOT NULL AND interval_value > 0)
    )
);

CREATE INDEX pms_task_templates_equipment_type_idx
    ON pms_task_templates (equipment_type_id, sort_order);

CREATE TABLE vessel_equipment (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    vessel_id uuid NOT NULL REFERENCES vessels (id),
    equipment_type_id uuid NOT NULL REFERENCES pms_equipment_types (id),
    label text NOT NULL,
    position text,
    is_active boolean NOT NULL DEFAULT true,
    rh_source_equipment_id uuid REFERENCES vessel_equipment (id),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT vessel_equipment_label_check CHECK (char_length(trim(label)) > 0),
    CONSTRAINT vessel_equipment_position_check CHECK (
        position IS NULL OR position IN ('PORT', 'STARBOARD', 'NO_1', 'NO_2', 'NO_3')
    )
);

CREATE INDEX vessel_equipment_vessel_idx
    ON vessel_equipment (vessel_id, is_active);

CREATE TABLE pms_executions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    vessel_equipment_id uuid NOT NULL REFERENCES vessel_equipment (id),
    task_template_id uuid NOT NULL REFERENCES pms_task_templates (id),
    done_on date NOT NULL,
    rh_at_done numeric(12, 1),
    note text NOT NULL DEFAULT '',
    done_by_user_id uuid REFERENCES users (id),
    created_at timestamptz NOT NULL DEFAULT now(),
    voided_at timestamptz
);

CREATE UNIQUE INDEX pms_executions_active_unique
    ON pms_executions (vessel_equipment_id, task_template_id, done_on)
    WHERE voided_at IS NULL;

CREATE INDEX pms_executions_equipment_task_idx
    ON pms_executions (vessel_equipment_id, task_template_id, done_on DESC);

-- +goose Down
DROP TABLE IF EXISTS pms_executions;
DROP TABLE IF EXISTS vessel_equipment;
DROP TABLE IF EXISTS pms_task_templates;
DROP TABLE IF EXISTS pms_equipment_types;

ALTER TABLE pms_monthly_task_templates RENAME CONSTRAINT pms_monthly_task_templates_department_check TO pms_task_templates_department_check;
ALTER TABLE pms_monthly_task_templates RENAME CONSTRAINT pms_monthly_task_templates_code_key TO pms_task_templates_code_key;
ALTER TABLE pms_monthly_task_templates RENAME CONSTRAINT pms_monthly_task_templates_pkey TO pms_task_templates_pkey;
ALTER TABLE pms_monthly_task_templates RENAME TO pms_task_templates;
