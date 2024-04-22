-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS players (
    id UUID PRIMARY KEY NOT NULL,
    user_id UUID UNIQUE NOT NULL REFERENCES users(id),
    name TEXT UNIQUE NOT NULL
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS players;
-- +goose StatementEnd
