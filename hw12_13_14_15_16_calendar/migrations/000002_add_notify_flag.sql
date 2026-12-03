-- +goose Up
ALTER TABLE events ADD COLUMN IF NOT EXISTS notify BOOLEAN NOT NULL DEFAULT false;

CREATE INDEX IF NOT EXISTS events_notify_starts_at_idx ON events (notify, starts_at);

-- +goose Down
DROP INDEX IF EXISTS events_notify_starts_at_idx;

ALTER TABLE events DROP COLUMN notify;
