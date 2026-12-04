-- +goose Up
CREATE UNIQUE INDEX idx_reminders_user_local_time
ON reminders (user_id, local_time);

-- +goose Down
DROP INDEX IF EXISTS idx_reminders_user_local_time;
