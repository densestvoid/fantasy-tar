-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS predictions (
    id UUID PRIMARY KEY NOT NULL,
    player_id UUID NOT NULL REFERENCES players(id),
    leg_id UUID NOT NULL REFERENCES legs(id),
    revealed BOOL NOT NULL
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS predictions;
-- +goose StatementEnd
