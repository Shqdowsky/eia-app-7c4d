import { expect, test, vi } from 'vitest';
import { makeStore } from '../../../store/store';
import { mockApi } from '../../../test/mockApi';
import { homeApi } from './homeApi';

test.each([
	['getBestSellers', { product_type: 'eGift Cards', limit: 15 }, '/api/home/best-sellers?limit=15&product_type=eGift+Cards'],
	['getBestSellers', { limit: 5 }, '/api/home/best-sellers?limit=5'],
	['getPopular', { product_type: 'Game', limit: 15 }, '/api/home/popular?limit=15&product_type=Game'],
] as const)('%s with %j requests %s', async (endpoint, args, expected) => {
	const requests = mockApi();
	await makeStore().dispatch(homeApi.endpoints[endpoint].initiate(args));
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
	await makeStore().dispatch(homeApi.endpoints.getHomeBanners.initiate());
	expect(path()).toBe('/api/home/banners');
});

test('getHomeCategories requests /api/home/categories', async () => {
	const path = stubEmptyFetch();
	await makeStore().dispatch(homeApi.endpoints.getHomeCategories.initiate());
	expect(path()).toBe('/api/home/categories');
});

test('getHomeGenres requests /api/home/genres', async () => {
	const path = stubEmptyFetch();
	await makeStore().dispatch(homeApi.endpoints.getHomeGenres.initiate());
	expect(path()).toBe('/api/home/genres');
});
