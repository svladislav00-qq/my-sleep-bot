-- +goose Up
CREATE TABLE users (
    ID BIGINT PRIMARY KEY,
    timezone TEXT NOT NULL DEFAULT 'Europe/Moscow'
);

-- +goose Down
DROP TABLE users;