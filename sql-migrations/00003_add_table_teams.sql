-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS teams (
    id UUID PRIMARY KEY NOT NULL,
    season_id UUID REFERENCES seasons(id),
    partner_a TEXT NOT NULL,
    partner_b TEXT NOT NULL
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS teams;
-- +goose StatementEnd
