-- +goose Up
ALTER TABLE pms_equipment_types
    DROP CONSTRAINT pms_equipment_types_code_check;

ALTER TABLE pms_equipment_types
    ADD COLUMN department text NOT NULL DEFAULT 'engine',
    ADD CONSTRAINT pms_equipment_types_department_check
        CHECK (department IN ('engine', 'deck')),
    ADD CONSTRAINT pms_equipment_types_code_format_check
        CHECK (code ~ '^[A-Z0-9_]+$');

ALTER TABLE pms_task_templates
    ADD COLUMN code text,
    ADD CONSTRAINT pms_task_templates_code_key UNIQUE (code);

ALTER TABLE pms_task_templates
    DROP CONSTRAINT pms_task_templates_interval_kind_check,
    DROP CONSTRAINT pms_task_templates_interval_value_check;

ALTER TABLE pms_task_templates
    ADD CONSTRAINT pms_task_templates_interval_kind_check CHECK (interval_kind IN (
        'DAILY', 'WEEKLY', 'WEEKS', 'MONTHLY', 'MONTHS', 'HOURS'
    )),
    ADD CONSTRAINT pms_task_templates_interval_value_check CHECK (
        (interval_kind IN ('DAILY', 'WEEKLY', 'MONTHLY') AND interval_value IS NULL)
        OR (interval_kind IN ('WEEKS', 'MONTHS', 'HOURS') AND interval_value IS NOT NULL AND interval_value > 0)
    );

ALTER TABLE vessel_equipment
    ADD CONSTRAINT vessel_equipment_vessel_label_key UNIQUE (vessel_id, label);

-- +goose Down
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM pms_equipment_types WHERE department = 'deck'
    ) THEN
        RAISE EXCEPTION 'cannot rollback PMS Deck migration while Deck data exists';
    END IF;
END $$;
-- +goose StatementEnd

ALTER TABLE vessel_equipment
    DROP CONSTRAINT vessel_equipment_vessel_label_key;

ALTER TABLE pms_task_templates
    DROP CONSTRAINT pms_task_templates_interval_kind_check,
    DROP CONSTRAINT pms_task_templates_interval_value_check,
    DROP CONSTRAINT pms_task_templates_code_key,
    DROP COLUMN code;

ALTER TABLE pms_task_templates
    ADD CONSTRAINT pms_task_templates_interval_kind_check CHECK (interval_kind IN (
        'DAILY', 'WEEKLY', 'MONTHLY', 'MONTHS', 'HOURS'
    )),
    ADD CONSTRAINT pms_task_templates_interval_value_check CHECK (
        (interval_kind IN ('DAILY', 'WEEKLY', 'MONTHLY') AND interval_value IS NULL)
        OR (interval_kind IN ('MONTHS', 'HOURS') AND interval_value IS NOT NULL AND interval_value > 0)
    );

ALTER TABLE pms_equipment_types
    DROP CONSTRAINT pms_equipment_types_code_format_check,
    DROP CONSTRAINT pms_equipment_types_department_check,
    DROP COLUMN department,
    ADD CONSTRAINT pms_equipment_types_code_check CHECK (code IN (
        'MAIN_ENGINE', 'GEAR_BOX', 'AUX_ENGINE', 'STEERING_GEAR', 'PUMP', 'OWS', 'TANK'
    ));
