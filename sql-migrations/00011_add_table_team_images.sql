-- +goose Up
-- +goose StatementBegin
CREATE TABLE team_images (
    id UUID PRIMARY KEY NOT NULL,
    team_id UUID REFERENCES teams(id),
    filepath TEXT UNIQUE NOT NULL
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS team_images;
-- +goose StatementEnd
