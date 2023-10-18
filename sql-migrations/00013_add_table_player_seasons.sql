-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS player_seasons (
    season_id UUID NOT NULL REFERENCES seasons(id),
    player_id UUID NOT NULL REFERENCES players(id),
    view_only BOOL NOT NULL
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS player_seasons;
-- +goose StatementEnd
