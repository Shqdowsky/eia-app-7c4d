package catalog

import (
	"reflect"
	"strings"
	"testing"
)

func ptr(n int) *int { return &n }

func TestBuildQuery(t *testing.T) {
	base := Params{Sort: "popularity", Page: 1, PageSize: 24}
	with := func(change func(*Params)) Params {
		p := base
		change(&p)
		return p
	}

	tests := []struct {
		name      string
		params    Params
		wantWhere string // empty means no WHERE after the offers join
		wantArgs  []any  // filter arguments, without limit and offset
		wantOrder string
		offset    int64
	}{
		{"no filters", base, "", nil, "p.popularity DESC, p.id", 0},
		{"platform", with(func(p *Params) { p.Platforms = []string{"Steam"} }),
			"p.platform = ANY($1)", []any{[]string{"Steam"}}, "p.popularity DESC, p.id", 0},
		{"region", with(func(p *Params) { p.Regions = []string{"Global"} }),
			"p.region = ANY($1)", []any{[]string{"Global"}}, "p.popularity DESC, p.id", 0},
		{"several genres", with(func(p *Params) { p.Genres = []string{"RPG", "Puzzle"} }),
			"p.genre = ANY($1)", []any{[]string{"RPG", "Puzzle"}}, "p.popularity DESC, p.id", 0},
		{"country", with(func(p *Params) { p.Countries = []string{"Germany"} }),
			"p.region = ANY($1)", []any{[]string{"Global", "Europe"}}, "p.popularity DESC, p.id", 0},
		{"unknown country matches nothing", with(func(p *Params) { p.Countries = []string{"Narnia"} }),
			"p.region = ANY($1)", []any{[]string{}}, "p.popularity DESC, p.id", 0},
		{"product type and system", with(func(p *Params) { p.ProductTypes, p.OperatingSystems = []string{"DLC"}, []string{"Mac"} }),
			"p.product_type = ANY($1) AND p.operating_systems && $2", []any{[]string{"DLC"}, []string{"Mac"}}, "p.popularity DESC, p.id", 0},
		{"price range", with(func(p *Params) { p.PriceMin, p.PriceMax = ptr(100), ptr(2000) }),
			"o.price_from_cents >= $1::bigint AND o.price_from_cents <= $2::bigint", []any{100, 2000}, "p.popularity DESC, p.id", 0},
		{"combined", with(func(p *Params) {
			p.Platforms, p.Genres, p.PriceMax = []string{"Xbox"}, []string{"RPG"}, ptr(500)
		}), "p.platform = ANY($1) AND p.genre = ANY($2) AND o.price_from_cents <= $3::bigint",
			[]any{[]string{"Xbox"}, []string{"RPG"}, 500}, "p.popularity DESC, p.id", 0},
		{"newest", with(func(p *Params) { p.Sort = "newest" }), "", nil, "p.release_date DESC, p.id", 0},
		{"price ascending", with(func(p *Params) { p.Sort = "price_asc" }), "", nil, "o.price_from_cents, p.id", 0},
		{"price descending", with(func(p *Params) { p.Sort = "price_desc" }), "", nil, "o.price_from_cents DESC, p.id", 0},
		{"unknown sort uses the default", with(func(p *Params) { p.Sort = "id; DROP TABLE products" }),
			"", nil, "p.popularity DESC, p.id", 0},
		{"third page", with(func(p *Params) { p.Page, p.PageSize = 3, 10 }), "", nil, "p.popularity DESC, p.id", 20},
		{"text query, sort unaffected", with(func(p *Params) { p.Query = "alpha" }),
			"(p.name ILIKE $2 OR word_similarity($1, p.name) >= 0.4)", []any{"alpha", "alpha%"}, "p.popularity DESC, p.id", 0},
		{"text query with relevance sort", with(func(p *Params) { p.Query, p.Sort = "alpha", relevanceSort }),
			"(p.name ILIKE $2 OR word_similarity($1, p.name) >= 0.4)", []any{"alpha", "alpha%"},
			"(p.name ILIKE $2) DESC, word_similarity($1, p.name) DESC, p.popularity DESC, p.id", 0},
		{"text query combined with a filter", with(func(p *Params) { p.Query, p.Platforms = "alpha", []string{"Steam"} }),
			"(p.name ILIKE $2 OR word_similarity($1, p.name) >= 0.4) AND p.platform = ANY($3)",
			[]any{"alpha", "alpha%", []string{"Steam"}}, "p.popularity DESC, p.id", 0},
		{"relevance without a query falls back to the default", with(func(p *Params) { p.Sort = relevanceSort }),
			"", nil, "p.popularity DESC, p.id", 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			page, count := buildQuery(tt.params)

			_, where, _ := strings.Cut(count.sql, "o.product_id = p.id")
			if got := strings.TrimPrefix(where, "\nWHERE "); got != tt.wantWhere {
				t.Errorf("where = %q, want %q", got, tt.wantWhere)
			}
			if !reflect.DeepEqual(count.args, tt.wantArgs) {
				t.Errorf("count args = %#v, want %#v", count.args, tt.wantArgs)
			}
			wantPageArgs := append(append([]any{}, tt.wantArgs...), tt.params.PageSize, tt.offset)
			if !reflect.DeepEqual(page.args, wantPageArgs) {
				t.Errorf("page args = %#v, want %#v", page.args, wantPageArgs)
			}
			if !strings.Contains(page.sql, "ORDER BY "+tt.wantOrder+"\n") {
				t.Errorf("sql does not order by %q:\n%s", tt.wantOrder, page.sql)
			}
		})
	}
}

func TestMatchClause(t *testing.T) {
	if sql, args := matchClause(""); sql != "" || args != nil {
		t.Errorf("matchClause(\"\") = %q, %v, want \"\", nil", sql, args)
	}
	sql, args := matchClause("alpha")
	wantSQL := "(p.name ILIKE $2 OR word_similarity($1, p.name) >= 0.4)"
	if sql != wantSQL {
		t.Errorf("sql = %q, want %q", sql, wantSQL)
	}
	if want := []any{"alpha", "alpha%"}; !reflect.DeepEqual(args, want) {
		t.Errorf("args = %#v, want %#v", args, want)
	}
}
