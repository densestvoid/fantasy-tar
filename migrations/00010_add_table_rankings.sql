-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS rankings (
    id UUID PRIMARY KEY NOT NULL,
    prediction_id UUID NOT NULL REFERENCES predictions(id),
    team_id UUID NOT NULL REFERENCES teams(id),
    rank INT NOT NULL
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS rankings;
-- +goose StatementEnd
