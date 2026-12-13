import { expect, test, vi } from 'vitest';
import { parseStoreParams } from '../features/store';
import { makeStore } from '../store/store';
import { mockApi } from '../test/mockApi';
import { api } from './api';

test.each([
	['', ''],
	['sort=popularity&page=1', ''],
	['platform=Steam&platform=Xbox&genre=RPG', '?platform=Steam&platform=Xbox&genre=RPG'],
	[
		'country=United+States&product_type=eGift+Cards&os=Windows&os=Mac&region=Global',
		'?region=Global&country=United+States&product_type=eGift+Cards&os=Windows&os=Mac',
	],
	['price_min=0&price_max=1000&sort=price_asc&page=2', '?price_min=0&price_max=1000&sort=price_asc&page=2'],
])('getProducts turns "%s" into /api/products%s', async (query, expected) => {
	const requests = mockApi();
	await makeStore().dispatch(api.endpoints.getProducts.initiate(parseStoreParams(new URLSearchParams(query))));
	expect(requests[0].pathname + requests[0].search).toBe(`/api/products${expected}`);
});

test.each([
	['getBestSellers', { product_type: 'eGift Cards', limit: 15 }, '/api/home/best-sellers?limit=15&product_type=eGift+Cards'],
	['getBestSellers', { limit: 5 }, '/api/home/best-sellers?limit=5'],
	['getPopular', { product_type: 'Game', limit: 15 }, '/api/home/popular?limit=15&product_type=Game'],
] as const)('%s with %j requests %s', async (endpoint, args, expected) => {
	const requests = mockApi();
	await makeStore().dispatch(api.endpoints[endpoint].initiate(args));
	expect(requests[0].pathname + requests[0].search).toBe(expected);
});

// Each home endpoint takes no arguments; one stubbed fetch records the path it asks for.
function stubEmptyFetch() {
	let requestUrl = '';
	vi.stubGlobal('fetch', async (request: Request) => {
		requestUrl = request.url;
		return new Response(JSON.stringify({ items: [] }));
	});
	return () => new URL(requestUrl).pathname;
}

test('getHomeBanners requests /api/home/banners', async () => {
	const path = stubEmptyFetch();
	await makeStore().dispatch(api.endpoints.getHomeBanners.initiate());
	expect(path()).toBe('/api/home/banners');
});

test('getHomeCategories requests /api/home/categories', async () => {
	const path = stubEmptyFetch();
	await makeStore().dispatch(api.endpoints.getHomeCategories.initiate());
	expect(path()).toBe('/api/home/categories');
});

test('getHomeGenres requests /api/home/genres', async () => {
	const path = stubEmptyFetch();
	await makeStore().dispatch(api.endpoints.getHomeGenres.initiate());
	expect(path()).toBe('/api/home/genres');
});

test('getProduct requests /api/products/<slug>, with the slug URL-encoded', async () => {
	let requestUrl = '';
	vi.stubGlobal('fetch', async (request: Request) => {
		requestUrl = request.url;
		return new Response(JSON.stringify({}));
	});
	await makeStore().dispatch(api.endpoints.getProduct.initiate('a slug/with spaces'));
	expect(new URL(requestUrl).pathname).toBe('/api/products/a%20slug%2Fwith%20spaces');
});
