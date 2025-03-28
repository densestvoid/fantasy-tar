-- +goose Up
-- +goose StatementBegin
ALTER TABLE legs
    ADD COLUMN air_datetime TIMESTAMP NOT NULL DEFAULT '2001-09-05';

ALTER TABLE player_legs
    ADD COLUMN submission_datetime TIMESTAMP NOT NULL DEFAULT NOW();
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE player_legs
    DROP COLUMN submission_datetime;

ALTER TABLE legs
    DROP COLUMN air_datetime;
-- +goose StatementEnd
