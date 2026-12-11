import { vi } from 'vitest';
import type { FilterOptions, ProductList, ProductSummary } from '../api/catalog';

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

// Stubs fetch and returns the product request URLs, in order.
export function mockApi(products: (url: URL) => ProductList | number = () => page([product()])) {
	const requests: URL[] = [];
	vi.stubGlobal('fetch', async (request: Request) => {
		const url = new URL(request.url);
		if (url.pathname === '/api/filters') return json(filters);
		if (url.pathname === '/healthz') return json({ status: 'ok', db: 'ok' });
		requests.push(url);
		const result = products(url);
		return typeof result === 'number' ? json({}, result) : json(result);
	});
	return requests;
}
