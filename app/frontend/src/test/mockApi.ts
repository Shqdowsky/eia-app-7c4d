import { vi } from 'vitest';
import type { Cart, CartItem } from '../features/cart';
import type { Order, OrderItem } from '../features/orders';
import type { FilterOptions, FilterValue, ProductDetail, ProductList, ProductOffer, ProductSummary } from '../shared';
import type { SearchSuggestion } from '../features/search';
import type { HomeBanner, HomeCategory } from '../features/home';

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

const unauthorized = { error: { code: 'unauthorized', message: 'sign in first' } };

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
		if (url.pathname === '/api/me') return json(unauthorized, 401);
		if (url.pathname === '/api/cart') return json(cart());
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

export function banner(overrides: Partial<HomeBanner> = {}): HomeBanner {
	return {
		id: 1,
		title: 'Top Steam deals',
		image_url: '/banners/banner-1.jpg',
		thumb_url: '/banners/banner-1-thumb.jpg',
		link_url: '/store?platform=Steam',
		...overrides,
	};
}

export function category(overrides: Partial<HomeCategory> = {}): HomeCategory {
	return { label: 'Game', kind: 'type', value: 'Game', icon: 'game', ...overrides };
}

// Stubs fetch for the five /api/home/* endpoints; each defaults to one item
// so a block under test renders its success state unless told otherwise.
export function mockHome(overrides: {
	banners?: HomeBanner[];
	categories?: HomeCategory[];
	genres?: FilterValue[];
	bestSellers?: (url: URL) => ProductSummary[];
	popular?: (url: URL) => ProductSummary[];
	status?: Partial<Record<'banners' | 'categories' | 'genres' | 'bestSellers' | 'popular', number>>;
} = {}) {
	const {
		banners = [banner()],
		categories = [category()],
		genres = [{ value: 'RPG', count: 5 }],
		bestSellers = () => [product()],
		popular = () => [product()],
		status = {},
	} = overrides;
	vi.stubGlobal('fetch', async (request: Request) => {
		const url = new URL(request.url);
		if (url.pathname === '/api/filters') return json(filters);
		if (url.pathname === '/api/me') return json(unauthorized, 401);
		if (url.pathname === '/api/cart') return json(cart());
		if (url.pathname === '/healthz') return json({ status: 'ok', db: 'ok' });
		if (url.pathname === '/api/home/banners') return json({ items: banners }, status.banners ?? 200);
		if (url.pathname === '/api/home/categories') return json({ items: categories }, status.categories ?? 200);
		if (url.pathname === '/api/home/genres') return json({ items: genres }, status.genres ?? 200);
		if (url.pathname === '/api/home/best-sellers') return json({ items: bestSellers(url) }, status.bestSellers ?? 200);
		if (url.pathname === '/api/home/popular') return json({ items: popular(url) }, status.popular ?? 200);
		return json({ error: { code: 'not_found', message: 'not found' } }, 404);
	});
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
		if (url.pathname === '/api/me') return json(unauthorized, 401);
		if (url.pathname === '/api/cart') return json(cart());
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

export const user = { id: 1, email: 'ada@example.com' };

// Stubs fetch for the auth endpoints, keeping the signed-in state like the cookie would.
// Set `failure` to make register and login fail. Returns the auth POSTs, in order.
export function mockAuth({ signedIn = false, failure }: { signedIn?: boolean; failure?: { status: number; code: string; retryAfter?: number } } = {}) {
	const posts: { path: string; body: unknown }[] = [];
	vi.stubGlobal('fetch', async (request: Request) => {
		const { pathname } = new URL(request.url);
		if (pathname === '/api/me') return signedIn ? json(user) : json(unauthorized, 401);
		if (pathname === '/api/cart') return json(cart());
		if (!pathname.startsWith('/api/auth/')) return json(notFound, 404);
		const text = await request.text();
		posts.push({ path: pathname, body: text ? JSON.parse(text) : undefined });
		if (pathname === '/api/auth/logout') {
			signedIn = false;
			return new Response(null, { status: 204 });
		}
		if (failure) {
			const response = json({ error: { code: failure.code, message: failure.code } }, failure.status);
			if (failure.retryAfter) response.headers.set('Retry-After', String(failure.retryAfter));
			return response;
		}
		signedIn = true;
		return json(user, pathname === '/api/auth/register' ? 201 : 200);
	});
	return posts;
}

export function cartItem(overrides: Partial<CartItem> = {}): CartItem {
	const item = {
		offer_id: 1,
		product_slug: 'star-farm',
		name: 'Star Farm',
		platform: 'Steam',
		region: 'Global',
		cover_url: null,
		seller_name: 'KeyVault',
		price_cents: 599,
		currency: 'EUR',
		quantity: 1,
		max_quantity: 10,
		available: true,
		...overrides,
	};
	return { line_total_cents: item.price_cents * item.quantity, ...item };
}

export function cart(items: CartItem[] = []): Cart {
	const available = items.filter((item) => item.available);
	return {
		items,
		count: available.reduce((sum, item) => sum + item.quantity, 0),
		total_cents: available.reduce((sum, item) => sum + item.line_total_cents, 0),
		currency: 'EUR',
	};
}

// A stateful cart, plus the product page and sign-in endpoints. Set `failure` to make cart writes fail.
// Returns every POST, PATCH and DELETE, in order.
export function mockCart(
	initial: CartItem[] = [],
	{ signedIn = false, failure }: { signedIn?: boolean; failure?: { status: number; code: string } } = {},
) {
	let items = initial;
	const writes: { method: string; path: string; body: unknown }[] = [];
	vi.stubGlobal('fetch', async (request: Request) => {
		const { pathname } = new URL(request.url);
		const { method } = request;
		if (method === 'GET') {
			if (pathname === '/api/cart') return json(cart(items));
			if (pathname === '/api/me') return signedIn ? json(user) : json(unauthorized, 401);
			if (pathname === '/api/filters') return json(filters);
			if (pathname === '/api/products/star-farm') return json(productDetail());
			return json(notFound, 404);
		}
		const text = await request.text();
		const body = text ? JSON.parse(text) : undefined;
		writes.push({ method, path: pathname, body });
		if (pathname === '/api/auth/login' || pathname === '/api/auth/register') {
			signedIn = true;
			// The server merges the guest cart into the account's.
			items = [...items, cartItem({ offer_id: 99, name: 'Saved Game' })];
			return json(user);
		}
		if (pathname === '/api/auth/logout') {
			signedIn = false;
			items = [];
			return new Response(null, { status: 204 });
		}
		if (failure) return json({ error: { code: failure.code, message: failure.code } }, failure.status);
		const offerId = method === 'POST' ? body.offer_id : Number(pathname.split('/').at(-1));
		const line = items.find((item) => item.offer_id === offerId);
		if (method === 'DELETE') items = items.filter((item) => item !== line);
		else if (!line) items = [...items, cartItem({ offer_id: offerId })];
		else {
			const quantity = method === 'POST' ? line.quantity + 1 : body.quantity;
			items = items.map((item) =>
				item === line ? cartItem({ ...line, quantity, line_total_cents: line.price_cents * quantity, available: true }) : item,
			);
		}
		return json(cart(items));
	});
	return writes;
}

export function order(overrides: Partial<Order> = {}): Order {
	return {
		id: 7,
		created_at: '2026-12-13T12:00:00Z',
		method: 'card',
		total_cents: 1198,
		currency: 'EUR',
		items: [orderItem()],
		...overrides,
	};
}

export function orderItem(overrides: Partial<OrderItem> = {}): OrderItem {
	return {
		product_slug: 'star-farm',
		name: 'Star Farm',
		platform: 'Steam',
		region: 'Global',
		cover_url: null,
		seller_name: 'KeyVault',
		price_cents: 599,
		quantity: 2,
		keys: ['DEMO-1A2B3-4C5D6-7E8F9', 'DEMO-0F1E2-D3C4B-5A697'],
		...overrides,
	};
}

interface ShopOptions {
	orders?: Order[];
	items?: CartItem[];
	signedIn?: boolean;
	// Makes "Pay" fail with this answer.
	failure?: { status: number; code: string };
	// What the cart holds after a failed "Pay", as when stock or a price changed.
	itemsAfterFailure?: CartItem[];
	// Status for the order reads.
	ordersStatus?: number;
}

// A stateful cart with checkout and orders: a successful checkout empties the cart and adds order 8.
// Returns the request paths of every GET, and every write with its body.
export function mockShop({ orders = [], items = [], signedIn = true, failure, itemsAfterFailure, ordersStatus }: ShopOptions = {}) {
	const reads: string[] = [];
	const writes: { path: string; body: unknown }[] = [];
	vi.stubGlobal('fetch', async (request: Request) => {
		const { pathname } = new URL(request.url);
		if (request.method !== 'GET') {
			const text = await request.text();
			writes.push({ path: pathname, body: text ? JSON.parse(text) : undefined });
			if (pathname === '/api/auth/logout') {
				signedIn = false;
				items = [];
				orders = [];
				return new Response(null, { status: 204 });
			}
			if (pathname !== '/api/checkout') return json(notFound, 404);
			if (failure) {
				items = itemsAfterFailure ?? items;
				return json({ error: { code: failure.code, message: failure.code } }, failure.status);
			}
			const bought = order({ id: 8, total_cents: cart(items).total_cents });
			orders = [bought, ...orders];
			items = [];
			return json(bought, 201);
		}
		reads.push(pathname);
		if (pathname === '/api/me') return signedIn ? json(user) : json(unauthorized, 401);
		if (pathname === '/api/cart') return json(cart(items));
		const id = pathname.match(/^\/api\/orders(?:\/(.+))?$/);
		if (!id) return json(notFound, 404);
		if (!signedIn) return json(unauthorized, 401);
		if (ordersStatus) return json({}, ordersStatus);
		if (id[1] === undefined) return json({ items: orders });
		const found = orders.find((item) => String(item.id) === id[1]);
		return found ? json(found) : json(notFound, 404);
	});
	return { reads, writes };
}
