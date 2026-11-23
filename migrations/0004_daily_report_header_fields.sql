-- +goose Up
ALTER TABLE daily_reports
    ADD COLUMN check_time text NOT NULL DEFAULT '',
    ADD COLUMN barge_name text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE daily_reports
    DROP COLUMN IF EXISTS barge_name,
    DROP COLUMN IF EXISTS check_time;
