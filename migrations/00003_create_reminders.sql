-- +goose Up
CREATE TABLE reminders (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id)
        ON DELETE CASCADE,

    local_time TIME NOT NULL,
    next_run_at TIMESTAMPTZ NOT NULL,

    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    last_sent_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    locked_until TIMESTAMPTZ
);

CREATE INDEX idx_reminders_next_run
ON reminders (next_run_at)
WHERE enabled = TRUE;

-- +goose Down
DROP TABLE reminders;