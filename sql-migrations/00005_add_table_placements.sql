-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS placements (
    id UUID PRIMARY KEY NOT NULL,
    leg_id UUID REFERENCES legs(id),
    team_id UUID REFERENCES teams(id),
    place INT NOT NULL,
    winner BOOL NOT NULL,
    eliminated BOOL NOT NULL
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS placements;
-- +goose StatementEnd
