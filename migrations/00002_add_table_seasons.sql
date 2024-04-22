-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS seasons (
    id UUID PRIMARY KEY NOT NULL,
    number INT UNIQUE NOT NULL
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS seasons;
-- +goose StatementEnd
