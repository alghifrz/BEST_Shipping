-- +goose Up
CREATE TABLE daily_report_photos (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    daily_report_id uuid NOT NULL REFERENCES daily_reports (id) ON DELETE CASCADE,
    storage_key text NOT NULL,
    original_name text NOT NULL DEFAULT '',
    content_type text NOT NULL DEFAULT 'application/octet-stream',
    size_bytes bigint NOT NULL DEFAULT 0,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX daily_report_photos_report_idx ON daily_report_photos (daily_report_id, created_at);

-- +goose Down
DROP TABLE IF EXISTS daily_report_photos;
