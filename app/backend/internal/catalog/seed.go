package catalog

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Shqdowsky/eia-app-7c4d/app/backend/internal/platform/httpx"
)

// seedSource is fixed so that every run produces the same data.
const seedSource = 42

var ErrAlreadySeeded = errors.New("products already exist")

type SeedCounts struct {
	Products int
	Sellers  int
	Offers   int
	Sales    int
	Banners  int
}

type seedSeller struct {
	name   string
	rating float64
}

type seedOffer struct {
	seller     int // index in the sellers slice
	priceCents int
	stock      int
	active     bool
}

type seedSale struct {
	quantity int
	age      time.Duration // how long before the seeding it was sold
}

type seedBanner struct {
	title, imageURL, thumbURL, linkURL string
}

type seedProduct struct {
	seedItem
	slug        string
	description string
	region      string
	popularity  int
	offers      []seedOffer
	sales       []seedSale
}

// Seed fills an empty catalog. With reset it replaces the existing one.
func Seed(ctx context.Context, pool *pgxpool.Pool, reset bool) (SeedCounts, error) {
	sellers, products := generate()
	counts := SeedCounts{Products: len(products), Sellers: len(sellers), Banners: len(seedBanners)}
	for _, p := range products {
		counts.Offers += len(p.offers)
		counts.Sales += len(p.sales)
	}

	// BeginFunc commits if the function returns nil and rolls back otherwise.
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if reset {
			for _, table := range []string{"sales", "offers", "products", "sellers", "banners"} {
				if _, err := tx.Exec(ctx, "DELETE FROM "+table); err != nil {
					return fmt.Errorf("delete %s: %w", table, err)
				}
			}
		} else {
			var exists bool
			if err := tx.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM products)").Scan(&exists); err != nil {
				return fmt.Errorf("check for products: %w", err)
			}
			if exists {
				return ErrAlreadySeeded
			}
		}
		return insert(ctx, tx, sellers, products)
	})
	if err != nil {
		return SeedCounts{}, err
	}
	return counts, nil
}

// insert sends everything in batches, because each separate round trip to a remote database is slow.
func insert(ctx context.Context, tx pgx.Tx, sellers []seedSeller, products []seedProduct) error {
	sellerIDs := make([]int64, len(sellers))
	productIDs := make([]int64, len(products))

	batch := &pgx.Batch{}
	for i, s := range sellers {
		batch.Queue("INSERT INTO sellers (name, rating) VALUES ($1, $2) RETURNING id", s.name, s.rating).
			QueryRow(func(row pgx.Row) error { return row.Scan(&sellerIDs[i]) })
	}
	for i, p := range products {
		batch.Queue(`INSERT INTO products (slug, name, description, platform, region, genre, release_date, popularity,
				product_type, operating_systems)
			VALUES ($1, $2, $3, $4, $5, $6, $7::text::date, $8, $9, $10) RETURNING id`,
			p.slug, p.name, p.description, p.platform, p.region, p.genre, p.releaseDate, p.popularity,
			p.productType, httpx.OrEmpty(p.operatingSystems)).
			QueryRow(func(row pgx.Row) error { return row.Scan(&productIDs[i]) })
	}
	if err := tx.SendBatch(ctx, batch).Close(); err != nil {
		return fmt.Errorf("insert sellers and products: %w", err)
	}

	var offers [][]any
	for i, p := range products {
		for _, o := range p.offers {
			offers = append(offers, []any{productIDs[i], sellerIDs[o.seller], o.priceCents, currencyEUR, o.stock, o.active})
		}
	}
	_, err := tx.CopyFrom(ctx, pgx.Identifier{"offers"},
		[]string{"product_id", "seller_id", "price_cents", "currency", "stock_count", "active"},
		pgx.CopyFromRows(offers))
	if err != nil {
		return fmt.Errorf("insert offers: %w", err)
	}
	// One key per unit of stock; the database then keeps stock_count equal to the available keys.
	_, err = tx.Exec(ctx, "INSERT INTO license_keys (offer_id) SELECT id FROM offers, generate_series(1, stock_count)")
	if err != nil {
		return fmt.Errorf("insert license keys: %w", err)
	}

	now := time.Now()
	var sales [][]any
	for i, p := range products {
		for _, s := range p.sales {
			sales = append(sales, []any{productIDs[i], s.quantity, now.Add(-s.age)})
		}
	}
	_, err = tx.CopyFrom(ctx, pgx.Identifier{"sales"},
		[]string{"product_id", "quantity", "sold_at"}, pgx.CopyFromRows(sales))
	if err != nil {
		return fmt.Errorf("insert sales: %w", err)
	}

	var banners [][]any
	for i, b := range seedBanners {
		banners = append(banners, []any{b.title, b.imageURL, b.thumbURL, b.linkURL, i + 1})
	}
	_, err = tx.CopyFrom(ctx, pgx.Identifier{"banners"},
		[]string{"title", "image_url", "thumb_url", "link_url", "position"}, pgx.CopyFromRows(banners))
	if err != nil {
		return fmt.Errorf("insert banners: %w", err)
	}
	return nil
}

func generate() ([]seedSeller, []seedProduct) {
	rng := rand.New(rand.NewSource(seedSource))

	sellers := make([]seedSeller, len(sellerNames))
	for i, name := range sellerNames {
		// 38 to 50 tenths, so 3.8 to 5.0.
		sellers[i] = seedSeller{name: name, rating: float64(38+rng.Intn(13)) / 10}
	}

	var items []seedItem
	for _, game := range seedGames {
		items = append(items, seedItem{game, typeGame, gameSystems(rng, game.platform)})
	}
	items = append(items, seedItems...)

	products := make([]seedProduct, len(items))
	for i, item := range items {
		products[i] = seedProduct{
			seedItem:    item,
			slug:        slugify(item.name + " " + item.platform),
			description: describe(item),
			region:      seedRegions[rng.Intn(len(seedRegions))],
			popularity:  rng.Intn(1001),
			offers:      generateOffers(rng, len(sellers)),
		}
	}
	// A second pass, so that adding sales did not change the products and offers above.
	for i := range products {
		products[i].sales = generateSales(rng, products[i].popularity)
	}
	return sellers, products
}

// gameSystems gives every PC game Windows and some of them Mac or Linux. Console games have none.
func gameSystems(rng *rand.Rand, platform string) []string {
	if platform != steam && platform != eaApp && platform != epicGames {
		return nil
	}
	systems := []string{windows}
	if rng.Intn(100) < 30 {
		systems = append(systems, mac)
	}
	if rng.Intn(100) < 20 {
		systems = append(systems, linux)
	}
	return systems
}

func describe(item seedItem) string {
	if item.productType == typeGame {
		return fmt.Sprintf("%s is a %s game. This is a digital key to activate on %s.",
			item.name, item.genre, item.platform)
	}
	return item.name + " is delivered as a digital code."
}

func generateOffers(rng *rand.Rand, sellerCount int) []seedOffer {
	base := 499 + rng.Intn(6999-499+1)
	count := 3 + rng.Intn(3)

	offers := make([]seedOffer, count)
	// Perm gives every offer of a product a different seller.
	for i, seller := range rng.Perm(sellerCount)[:count] {
		offer := seedOffer{
			seller:     seller,
			priceCents: base * (70 + rng.Intn(61)) / 100,
			stock:      1 + rng.Intn(50),
			active:     true,
		}
		// About 5% of offers are unavailable. The first one never is, so no product disappears.
		if i > 0 && rng.Intn(100) < 7 {
			if rng.Intn(2) == 0 {
				offer.stock = 0
			} else {
				offer.active = false
			}
		}
		offers[i] = offer
	}
	return offers
}

// generateSales gives about 10% of products no sales, so the best seller fallback is exercised.
// The others get 1 to 12 sales in the last 90 days, more on average when popular.
func generateSales(rng *rand.Rand, popularity int) []seedSale {
	if rng.Intn(10) == 0 {
		return nil
	}
	sales := make([]seedSale, 1+rng.Intn(1+popularity*11/1000))
	for i := range sales {
		sales[i] = seedSale{quantity: 1 + rng.Intn(5), age: time.Duration(rng.Intn(90*24)) * time.Hour}
	}
	return sales
}

var plainLetters = strings.NewReplacer("'", "", "’", "", "é", "e", "ō", "o", "ö", "o")

func slugify(text string) string {
	words := strings.FieldsFunc(plainLetters.Replace(strings.ToLower(text)), func(r rune) bool {
		return (r < 'a' || r > 'z') && (r < '0' || r > '9')
	})
	return strings.Join(words, "-")
}
