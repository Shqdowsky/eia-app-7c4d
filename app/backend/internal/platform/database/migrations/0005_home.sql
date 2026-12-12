-- +goose Up
CREATE TABLE banners (
	id bigserial PRIMARY KEY,
	title text NOT NULL,
	image_url text NOT NULL,
	thumb_url text NOT NULL,
	link_url text NOT NULL,
	position integer NOT NULL,
	active boolean NOT NULL DEFAULT true
);

CREATE TABLE sales (
	id bigserial PRIMARY KEY,
	product_id bigint NOT NULL REFERENCES products (id) ON DELETE CASCADE,
	quantity integer NOT NULL CHECK (quantity > 0),
	sold_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX sales_product_id_idx ON sales (product_id);

-- +goose Down
DROP TABLE sales;
DROP TABLE banners;
