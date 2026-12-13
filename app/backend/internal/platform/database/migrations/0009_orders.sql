-- +goose Up
-- An order keeps its own copies and references no offer or product: the seed command deletes those.
CREATE TABLE orders (
	id bigserial PRIMARY KEY,
	user_id bigint NOT NULL REFERENCES users (id) ON DELETE CASCADE,
	method text NOT NULL,
	total_cents integer NOT NULL,
	currency text NOT NULL,
	created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX orders_user_id_idx ON orders (user_id);

CREATE TABLE order_items (
	id bigserial PRIMARY KEY,
	order_id bigint NOT NULL REFERENCES orders (id) ON DELETE CASCADE,
	product_slug text NOT NULL,
	name text NOT NULL,
	platform text NOT NULL,
	region text NOT NULL,
	cover_url text,
	seller_name text NOT NULL,
	price_cents integer NOT NULL,
	quantity integer NOT NULL CHECK (quantity > 0),
	keys text[] NOT NULL
);

CREATE INDEX order_items_order_id_idx ON order_items (order_id);

-- +goose Down
DROP TABLE order_items;
DROP TABLE orders;
