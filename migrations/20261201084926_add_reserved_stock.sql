-- +goose Up
ALTER TABLE products
ADD COLUMN reserved_stock INTEGER NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE products
DROP COLUMN reserved_stock;
