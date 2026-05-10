-- +goose Up
-- +goose StatementBegin
ALTER TABLE products ADD COLUMN is_available boolean DEFAULT true;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE products DROP COLUMN IF EXISTS is_available;
-- +goose StatementEnd
