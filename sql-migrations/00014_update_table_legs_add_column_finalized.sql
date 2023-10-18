-- +goose Up
-- +goose StatementBegin
ALTER TABLE legs ADD COLUMN IF NOT EXISTS finalized bool;
UPDATE legs SET finalized = false;
ALTER TABLE legs ALTER COLUMN finalized SET NOT NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE legs DROP COLUMN IF EXISTS finalized;
-- +goose StatementEnd
