-- +goose Up
CREATE EXTENSION IF NOT EXISTS pg_trgm;

-- +goose Down
-- Intentionally empty: the extension may be shared with other schemas, so we leave it in place.
