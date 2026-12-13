-- +goose Up
CREATE INDEX products_name_trgm_idx ON products USING gin (name gin_trgm_ops);

-- +goose Down
DROP INDEX products_name_trgm_idx;
