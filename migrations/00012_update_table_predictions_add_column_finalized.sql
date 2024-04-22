-- +goose Up
-- +goose StatementBegin
ALTER TABLE predictions ADD COLUMN IF NOT EXISTS finalized bool;
UPDATE predictions SET finalized = true;
ALTER TABLE predictions ALTER COLUMN finalized SET NOT NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE predictions DROP COLUMN IF EXISTS finalized;
-- +goose StatementEnd
