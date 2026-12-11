import { vi } from 'vitest';
import type {
	FilterOptions,
	ProductDetail,
	ProductList,
	ProductOffer,
	ProductSummary,
	SearchSuggestion,
} from '../api/catalog';

export function product(overrides: Partial<ProductSummary> = {}): ProductSummary {
	return {
		id: 1,
		slug: 'star-farm',
		name: 'Star Farm',
		platform: 'Steam',
		region: 'Global',
		genre: 'RPG',
		cover_url: null,
		release_date: '2020-01-01',
		price_from_cents: 599,
		currency: 'EUR',
		offers_count: 4,
		...overrides,
	};
}

export function offer(overrides: Partial<ProductOffer> = {}): ProductOffer {
	return {
		id: 1,
		seller_name: 'KeyVault',
		seller_rating: 4.7,
		price_cents: 599,
		currency: 'EUR',
		stock_count: 12,
		...overrides,
	};
}

export function productDetail(overrides: Partial<ProductDetail> = {}): ProductDetail {
	return {
		id: 1,
		slug: 'star-farm',
		name: 'Star Farm',
		description: 'A farming adventure in a small, sunlit valley.',
		platform: 'Steam',
		region: 'Global',
		genre: 'RPG',
		product_type: 'Game',
		operating_systems: ['Windows'],
		cover_url: null,
		release_date: '2020-01-01',
		price_from_cents: 599,
		currency: 'EUR',
		offers: [offer()],
		...overrides,
	};
}

const values = (...names: string[]) => names.map((value, index) => ({ value, count: index + 1 }));

export const filters: FilterOptions = {
	platforms: values('Steam', 'Xbox'),
	regions: values('Europe', 'Global'),
	genres: values('Racing', 'RPG', ...Array.from({ length: 8 }, (_, index) => `Genre ${index + 3}`)),
	countries: values('Austria', 'Brazil', 'Canada'),
	product_types: values('Game'),
	operating_systems: [],
	price: { min_cents: 199, max_cents: 6999, currency: 'EUR' },
};

export const page = (items: ProductSummary[], total = items.length): ProductList => ({
	items,
	page: 1,
	page_size: 24,
	total,
});

const json = (body: unknown, status = 200) =>
	new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } });

const notFound = { error: { code: 'not_found', message: 'product not found' } };

// Stubs fetch and returns the product-list request URLs, in order.
export function mockApi(
	products: (url: URL) => ProductList | number = () => page([product()]),
	detail: (slug: string) => ProductDetail | number = () => productDetail(),
) {
	const requests: URL[] = [];
	vi.stubGlobal('fetch', async (request: Request) => {
		const url = new URL(request.url);
		if (url.pathname === '/api/filters') return json(filters);
		if (url.pathname === '/healthz') return json({ status: 'ok', db: 'ok' });
		const slug = url.pathname.match(/^\/api\/products\/(.+)$/)?.[1];
		if (slug !== undefined) {
			const result = detail(decodeURIComponent(slug));
			return typeof result === 'number' ? json(notFound, result) : json(result);
		}
		requests.push(url);
		const result = products(url);
		return typeof result === 'number' ? json({}, result) : json(result);
	});
	return requests;
}

export function suggestion(overrides: Partial<SearchSuggestion> = {}): SearchSuggestion {
	return {
		id: 12,
		slug: 'the-witcher-3',
		name: 'The Witcher 3',
		platform: 'Steam',
		price_from_cents: 599,
		currency: 'EUR',
		...overrides,
	};
}

// Stubs fetch for the search endpoints and returns the request URLs, in order.
export function mockSearch(
	suggestions: SearchSuggestion[] = [suggestion()],
	results: (url: URL) => ProductList | number = () => page([product()]),
) {
	const requests: URL[] = [];
	vi.stubGlobal('fetch', async (request: Request) => {
		const url = new URL(request.url);
		if (url.pathname === '/api/filters') return json(filters);
		if (url.pathname === '/healthz') return json({ status: 'ok', db: 'ok' });
		const detail = url.pathname.match(/^\/api\/products\/(.+)$/);
		if (detail) return json(productDetail({ slug: decodeURIComponent(detail[1]) }));
		requests.push(url);
		if (url.pathname === '/api/search/suggest') return json({ items: suggestions });
		const result = results(url);
		return typeof result === 'number' ? json({}, result) : json(result);
	});
	return requests;
}
