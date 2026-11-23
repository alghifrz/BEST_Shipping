-- +goose Up
ALTER TABLE pms_task_templates
    ADD COLUMN department text NOT NULL DEFAULT 'deck',
    ADD CONSTRAINT pms_task_templates_department_check CHECK (department IN ('engine', 'deck'));

ALTER TABLE pms_checklists
    ADD COLUMN department text NOT NULL DEFAULT 'deck',
    ADD CONSTRAINT pms_checklists_department_check CHECK (department IN ('engine', 'deck'));

ALTER TABLE pms_checklists DROP CONSTRAINT pms_checklists_vessel_period_key;
ALTER TABLE pms_checklists
    ADD CONSTRAINT pms_checklists_vessel_period_dept_key UNIQUE (vessel_id, period, department);

ALTER TABLE notifications
    ADD COLUMN department text NOT NULL DEFAULT '';

UPDATE notifications
SET department = 'deck'
WHERE kind = 'pms_monthly' AND department = '';

ALTER TABLE notifications DROP CONSTRAINT notifications_recipient_kind_period_key;
ALTER TABLE notifications
    ADD CONSTRAINT notifications_recipient_kind_period_dept_key
    UNIQUE (recipient_user_id, kind, period, department);

-- +goose Down
ALTER TABLE notifications DROP CONSTRAINT notifications_recipient_kind_period_dept_key;
ALTER TABLE notifications
    ADD CONSTRAINT notifications_recipient_kind_period_key
    UNIQUE (recipient_user_id, kind, period);
ALTER TABLE notifications DROP COLUMN department;

ALTER TABLE pms_checklists DROP CONSTRAINT pms_checklists_vessel_period_dept_key;
ALTER TABLE pms_checklists
    ADD CONSTRAINT pms_checklists_vessel_period_key UNIQUE (vessel_id, period);
ALTER TABLE pms_checklists DROP CONSTRAINT pms_checklists_department_check;
ALTER TABLE pms_checklists DROP COLUMN department;

ALTER TABLE pms_task_templates DROP CONSTRAINT pms_task_templates_department_check;
ALTER TABLE pms_task_templates DROP COLUMN department;
