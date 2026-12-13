-- +goose Up
CREATE TABLE products (
	id bigserial PRIMARY KEY,
	slug text NOT NULL UNIQUE,
	name text NOT NULL,
	description text NOT NULL,
	platform text NOT NULL,
	region text NOT NULL,
	genre text NOT NULL,
	cover_url text,
	release_date date NOT NULL,
	popularity integer NOT NULL DEFAULT 0,
	created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE sellers (
	id bigserial PRIMARY KEY,
	name text NOT NULL,
	rating numeric(2,1) NOT NULL CHECK (rating BETWEEN 0 AND 5)
);

CREATE TABLE offers (
	id bigserial PRIMARY KEY,
	product_id bigint NOT NULL REFERENCES products (id) ON DELETE CASCADE,
	seller_id bigint NOT NULL REFERENCES sellers (id),
	price_cents integer NOT NULL CHECK (price_cents > 0),
	currency text NOT NULL DEFAULT 'EUR',
	stock_count integer NOT NULL CHECK (stock_count >= 0),
	active boolean NOT NULL DEFAULT true,
	UNIQUE (product_id, seller_id)
);

CREATE INDEX offers_product_id_idx ON offers (product_id);
CREATE INDEX products_platform_region_idx ON products (platform, region);
CREATE INDEX products_genre_idx ON products (genre);

-- +goose Down
DROP TABLE offers;
DROP TABLE sellers;
DROP TABLE products;
