-- +goose Up
-- +goose StatementBegin
ALTER TABLE products
ADD COLUMN is_available boolean DEFAULT true,
ADD COLUMN image_url text,
ADD COLUMN shop_id text,
ADD COLUMN shop_name text;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE products
DROP COLUMN is_available,
DROP COLUMN image_url,
DROP COLUMN shop_id,
DROP COLUMN shop_name;
-- +goose StatementEnd
