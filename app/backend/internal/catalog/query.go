package catalog

import (
	"fmt"
	"math"
	"strings"
)

// listedProducts is the "listed in the store" rule: only products with an active offer in stock.
const listedProducts = `
FROM products p
JOIN (
	SELECT product_id, min(price_cents) AS price_from_cents, min(currency) AS currency, count(*) AS offers_count
	FROM offers
	WHERE active AND stock_count > 0
	GROUP BY product_id
) o ON o.product_id = p.id`

const defaultSort = "popularity"

// relevanceSort is not a value a client can pass in sort; it is chosen automatically
// when q is given and sort is not, same matching and ranking as the old /api/search (D69).
const relevanceSort = "relevance"

var orderBy = map[string]string{
	defaultSort:  "p.popularity DESC, p.id",
	"newest":     "p.release_date DESC, p.id",
	"price_asc":  "o.price_from_cents, p.id",
	"price_desc": "o.price_from_cents DESC, p.id",
}

// likePrefix escapes %, _ and \ so they match literally, then adds the wildcard suffix for "starts with".
func likePrefix(q string) string {
	q = strings.ReplaceAll(q, `\`, `\\`)
	q = strings.ReplaceAll(q, "%", `\%`)
	q = strings.ReplaceAll(q, "_", `\_`)
	return q + "%"
}

type query struct {
	sql  string
	args []any
}

// buildQuery returns the query for one page and the query that counts all matches.
// User input only ever goes into args, never into the SQL text.
func buildQuery(p Params) (page, count query) {
	var conditions []string
	var args []any
	// add appends one condition; %d becomes the number of its placeholder.
	add := func(condition string, arg any) {
		args = append(args, arg)
		conditions = append(conditions, fmt.Sprintf(condition, len(args)))
	}

	// $queryPos is the raw query (for word similarity), $prefixPos its escaped ILIKE prefix pattern (D69).
	var queryPos, prefixPos int
	if p.Query != "" {
		args = append(args, p.Query, likePrefix(p.Query))
		queryPos, prefixPos = len(args)-1, len(args)
		conditions = append(conditions, fmt.Sprintf("(p.name ILIKE $%d OR word_similarity($%d, p.name) >= 0.4)", prefixPos, queryPos))
	}

	if len(p.Platforms) > 0 {
		add("p.platform = ANY($%d)", p.Platforms)
	}
	if len(p.Regions) > 0 {
		add("p.region = ANY($%d)", p.Regions)
	}
	if len(p.Genres) > 0 {
		add("p.genre = ANY($%d)", p.Genres)
	}
	if len(p.Countries) > 0 {
		add("p.region = ANY($%d)", regionsFor(p.Countries))
	}
	if len(p.ProductTypes) > 0 {
		add("p.product_type = ANY($%d)", p.ProductTypes)
	}
	if len(p.OperatingSystems) > 0 {
		// && is true if the two arrays share a value.
		add("p.operating_systems && $%d", p.OperatingSystems)
	}
	// The casts keep a very large price from overflowing the integer column type.
	if p.PriceMin != nil {
		add("o.price_from_cents >= $%d::bigint", *p.PriceMin)
	}
	if p.PriceMax != nil {
		add("o.price_from_cents <= $%d::bigint", *p.PriceMax)
	}

	from := listedProducts
	if len(conditions) > 0 {
		from += "\nWHERE " + strings.Join(conditions, " AND ")
	}
	count = query{sql: "SELECT count(*)" + from, args: args}

	var order string
	if p.Sort == relevanceSort && p.Query != "" {
		order = fmt.Sprintf("(p.name ILIKE $%d) DESC, word_similarity($%d, p.name) DESC, p.popularity DESC, p.id", prefixPos, queryPos)
	} else if o, ok := orderBy[p.Sort]; ok {
		order = o
	} else {
		order = orderBy[defaultSort]
	}
	// Capping the page number keeps the offset from overflowing.
	offset := int64(min(p.Page-1, math.MaxInt32)) * int64(p.PageSize)

	page = query{
		sql: `SELECT p.id, p.slug, p.name, p.platform, p.region, p.genre, NULLIF(p.cover_url, ''),
	to_char(p.release_date, 'YYYY-MM-DD'), o.price_from_cents, o.currency, o.offers_count` +
			from + fmt.Sprintf("\nORDER BY %s\nLIMIT $%d OFFSET $%d", order, len(args)+1, len(args)+2),
		args: append(args[:len(args):len(args)], p.PageSize, offset),
	}
	return page, count
}
