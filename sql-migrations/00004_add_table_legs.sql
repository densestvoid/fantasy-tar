-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS legs (
    id UUID PRIMARY KEY NOT NULL,
    season_id UUID REFERENCES seasons(id),
    number INT NOT NULL,
    locale TEXT NOT NULL,
    weight INT NOT NULL
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS legs;
-- +goose StatementEnd
