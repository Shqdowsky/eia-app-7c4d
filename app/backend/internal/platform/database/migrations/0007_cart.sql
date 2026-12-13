-- +goose Up
-- A cart belongs to an account (user_id) or to a guest (token_hash).
CREATE TABLE carts (
	id bigserial PRIMARY KEY,
	user_id bigint UNIQUE REFERENCES users (id) ON DELETE CASCADE,
	token_hash bytea UNIQUE,
	updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE cart_items (
	cart_id bigint NOT NULL REFERENCES carts (id) ON DELETE CASCADE,
	-- Cascade, because the seed command deletes offers.
	offer_id bigint NOT NULL REFERENCES offers (id) ON DELETE CASCADE,
	quantity integer NOT NULL CHECK (quantity > 0),
	added_at timestamptz NOT NULL DEFAULT now(),
	PRIMARY KEY (cart_id, offer_id)
);

-- +goose Down
DROP TABLE cart_items;
DROP TABLE carts;
