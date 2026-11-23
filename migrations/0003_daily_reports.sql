-- +goose Up
CREATE TABLE daily_reports (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    vessel_id uuid NOT NULL REFERENCES vessels (id),
    report_date date NOT NULL,
    inspector_name text NOT NULL,
    operational_status text NOT NULL,
    status_me text NOT NULL,
    status_ae text NOT NULL,
    status_steering text NOT NULL,
    remarks text NOT NULL DEFAULT '',
    rh_me_p numeric(12, 1),
    rh_me_s numeric(12, 1),
    rh_ae_1 numeric(12, 1),
    rh_ae_2 numeric(12, 1),
    rh_ae_3 numeric(12, 1),
    submitted_by uuid NOT NULL REFERENCES users (id),
    submitted_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT daily_reports_vessel_date_key UNIQUE (vessel_id, report_date),
    CONSTRAINT daily_reports_operational_status_check CHECK (
        operational_status IN ('bisa_berlayar', 'perlu_pemeriksaan', 'tidak_bisa_berlayar')
    ),
    CONSTRAINT daily_reports_status_me_check CHECK (status_me IN ('baik', 'kurang_baik')),
    CONSTRAINT daily_reports_status_ae_check CHECK (status_ae IN ('baik', 'kurang_baik')),
    CONSTRAINT daily_reports_status_steering_check CHECK (status_steering IN ('baik', 'kurang_baik'))
);

CREATE INDEX daily_reports_report_date_idx ON daily_reports (report_date DESC);
CREATE INDEX daily_reports_vessel_id_idx ON daily_reports (vessel_id);

CREATE TABLE daily_report_items (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    daily_report_id uuid NOT NULL REFERENCES daily_reports (id) ON DELETE CASCADE,
    item_code text NOT NULL,
    item_label text NOT NULL,
    value text NOT NULL,
    remarks text NOT NULL DEFAULT '',
    sort_order int NOT NULL DEFAULT 0,
    CONSTRAINT daily_report_items_report_code_key UNIQUE (daily_report_id, item_code),
    CONSTRAINT daily_report_items_value_check CHECK (value IN ('baik', 'kurang_baik'))
);

CREATE INDEX daily_report_items_report_id_idx ON daily_report_items (daily_report_id);

-- +goose Down
DROP TABLE IF EXISTS daily_report_items;
DROP TABLE IF EXISTS daily_reports;
