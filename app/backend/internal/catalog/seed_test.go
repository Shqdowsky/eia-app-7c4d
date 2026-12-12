package catalog

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/platform/media"
)

func TestGenerate(t *testing.T) {
	sellers, products := generate()

	if len(sellers) < 8 || len(sellers) > 10 {
		t.Errorf("sellers = %d, want 8 to 10", len(sellers))
	}
	for _, s := range sellers {
		if s.rating < 3.8 || s.rating > 5 {
			t.Errorf("rating of %s = %v", s.name, s.rating)
		}
	}
	if len(products) != 198 {
		t.Errorf("products = %d, want 198", len(products))
	}

	slugs := map[string]bool{}
	seen := map[string]int{}
	total, unavailable := 0, 0
	for _, p := range products {
		if slugs[p.slug] {
			t.Errorf("duplicate slug %s", p.slug)
		}
		slugs[p.slug] = true
		seen[p.platform]++
		seen[p.region]++
		seen[p.genre]++
		seen[p.productType]++
		for _, system := range p.operatingSystems {
			seen[system]++
		}
		if p.productType == typeGame && (p.platform == "" || p.genre == "") {
			t.Errorf("game %s has no platform or genre", p.name)
		}

		if len(p.offers) < 3 || len(p.offers) > 5 {
			t.Errorf("%s has %d offers", p.name, len(p.offers))
		}
		offerSellers := map[int]bool{}
		available := false
		for _, o := range p.offers {
			offerSellers[o.seller] = true
			total++
			if o.active && o.stock > 0 {
				available = true
			} else {
				unavailable++
			}
		}
		if len(offerSellers) != len(p.offers) {
			t.Errorf("%s has two offers from one seller", p.name)
		}
		if !available {
			t.Errorf("%s has no available offer", p.name)
		}
	}

	for _, productType := range []string{typeEGiftCard, typeGamingECard} {
		if seen[productType] != 16 {
			t.Errorf("%s products = %d, want 16", productType, seen[productType])
		}
	}

	unsold, rows := 0, map[bool]int{}
	for _, p := range products {
		if len(p.sales) == 0 {
			unsold++
		}
		if len(p.sales) > 12 {
			t.Errorf("%s has %d sales", p.name, len(p.sales))
		}
		rows[p.popularity >= 500] += len(p.sales)
		for _, s := range p.sales {
			if s.quantity < 1 || s.quantity > 5 || s.age < 0 || s.age >= 90*24*time.Hour {
				t.Errorf("%s has a bad sale: %+v", p.name, s)
			}
		}
	}
	if percent := unsold * 100 / len(products); percent < 5 || percent > 15 {
		t.Errorf("products without sales = %d%%, want about 10%%", percent)
	}
	if rows[true] <= rows[false] {
		t.Errorf("popular products have %d sales, others %d", rows[true], rows[false])
	}
	if len(seedBanners) != 4 {
		t.Errorf("banners = %d, want 4", len(seedBanners))
	}

	values := slices.Concat(seedRegions,
		[]string{steam, xbox, playStation, nintendo, eaApp, epicGames},
		[]string{action, adventure, rpg, shooter, strategy, simulation, sports, racing, puzzle, indie},
		[]string{typeGame, typeDLC, typeSoftware, typeGamePoints, typeEGiftCard, typeGamingECard, typeSubscription, typeTopUp},
		[]string{windows, mac, linux})
	delete(seen, "") // products that are not games may have no platform or genre
	for _, value := range values {
		if seen[value] < 3 {
			t.Errorf("%q is used by %d products, want several", value, seen[value])
		}
	}
	if len(seen) != len(values) {
		t.Errorf("unexpected platform, region or genre value: %v", seen)
	}

	if percent := unavailable * 100 / total; percent < 3 || percent > 7 {
		t.Errorf("unavailable offers = %d%%, want about 5%%", percent)
	}

	againSellers, againProducts := generate()
	if !reflect.DeepEqual(sellers, againSellers) || !reflect.DeepEqual(products, againProducts) {
		t.Error("generate is not deterministic")
	}
}

func TestSlugify(t *testing.T) {
	tests := []struct{ in, want string }{
		{"The Witcher 3: Wild Hunt Steam", "the-witcher-3-wild-hunt-steam"},
		{"Pokémon Scarlet Nintendo", "pokemon-scarlet-nintendo"},
		{"God of War Ragnarök PlayStation", "god-of-war-ragnarok-playstation"},
		{"Baldur's Gate 3 EA App", "baldurs-gate-3-ea-app"},
	}
	for _, tt := range tests {
		if got := slugify(tt.in); got != tt.want {
			t.Errorf("slugify(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestSeedBannerImagesExist(t *testing.T) {
	handler := media.Handler()
	for _, banner := range seedBanners {
		for _, path := range []string{banner.imageURL, banner.thumbURL} {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
			if rec.Code != http.StatusOK {
				t.Errorf("%s: status = %d", path, rec.Code)
			}
		}
	}
}
