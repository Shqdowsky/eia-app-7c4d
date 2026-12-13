-- +goose Up

-- offers.stock_count is the number of available keys of the offer. The triggers below keep it so.

-- +goose StatementBegin
CREATE FUNCTION new_license_key() RETURNS text LANGUAGE sql VOLATILE AS $$
	SELECT regexp_replace(upper(replace(gen_random_uuid()::text, '-', '')),
		'^(.{5})(.{5})(.{5}).*$', 'DEMO-\1-\2-\3')
$$;
-- +goose StatementEnd

CREATE TABLE license_keys (
	id bigserial PRIMARY KEY,
	offer_id bigint NOT NULL REFERENCES offers (id) ON DELETE CASCADE,
	key_value text NOT NULL UNIQUE DEFAULT new_license_key(),
	status text NOT NULL DEFAULT 'available' CHECK (status IN ('available', 'reserved', 'sold')),
	sold_at timestamptz
);

CREATE INDEX license_keys_offer_status_idx ON license_keys (offer_id, status);

INSERT INTO license_keys (offer_id) SELECT id FROM offers, generate_series(1, stock_count);

-- +goose StatementBegin
CREATE FUNCTION sync_offer_stock(target bigint) RETURNS void LANGUAGE plpgsql AS $$
BEGIN
	-- Lock first, so that the count below also sees the keys a concurrent sale just committed.
	PERFORM 1 FROM offers WHERE id = target FOR NO KEY UPDATE;
	UPDATE offers
	SET stock_count = (SELECT count(*) FROM license_keys WHERE offer_id = target AND status = 'available')
	WHERE id = target;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION license_keys_changed() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
	IF TG_OP <> 'INSERT' THEN
		PERFORM sync_offer_stock(OLD.offer_id);
	END IF;
	IF TG_OP <> 'DELETE' THEN
		PERFORM sync_offer_stock(NEW.offer_id);
	END IF;
	RETURN NULL;
END $$;
-- +goose StatementEnd

CREATE TRIGGER license_keys_sync_stock AFTER INSERT OR UPDATE OR DELETE ON license_keys
	FOR EACH ROW EXECUTE FUNCTION license_keys_changed();

-- A stock_count written by hand is replaced by the real count, for offers that have keys.
-- +goose StatementBegin
CREATE FUNCTION offers_keep_stock() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
	IF EXISTS (SELECT 1 FROM license_keys WHERE offer_id = NEW.id) THEN
		NEW.stock_count := (SELECT count(*) FROM license_keys WHERE offer_id = NEW.id AND status = 'available');
	END IF;
	RETURN NEW;
END $$;
-- +goose StatementEnd

CREATE TRIGGER offers_keep_stock BEFORE UPDATE OF stock_count ON offers
	FOR EACH ROW EXECUTE FUNCTION offers_keep_stock();

-- +goose Down
DROP TRIGGER offers_keep_stock ON offers;
DROP TABLE license_keys;
DROP FUNCTION offers_keep_stock();
DROP FUNCTION license_keys_changed();
DROP FUNCTION sync_offer_stock(bigint);
DROP FUNCTION new_license_key();
