-- +goose Up
ALTER TABLE products
	ADD COLUMN product_type text NOT NULL DEFAULT 'Game',
	ADD COLUMN operating_systems text[] NOT NULL DEFAULT '{}';

-- +goose Down
ALTER TABLE products
	DROP COLUMN product_type,
	DROP COLUMN operating_systems;
