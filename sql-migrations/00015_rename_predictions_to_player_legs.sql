-- +goose Up
-- +goose StatementBegin
ALTER TABLE predictions RENAME TO player_legs;
ALTER TABLE rankings RENAME prediction_id TO player_leg_id;
ALTER TABLE rankings RENAME CONSTRAINT rankings_prediction_id_fkey TO rankings_player_leg_id_fkey;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE rankings RENAME CONSTRAINT rankings_player_leg_id_fkey TO rankings_prediction_id_fkey;
ALTER TABLE rankings RENAME player_leg_id TO prediction_id;
ALTER TABLE player_legs RENAME TO predictions;
-- +goose StatementEnd
