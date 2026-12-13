import { expect, test, vi } from 'vitest';
import { makeStore } from '../../store/store';
import { catalogApi } from './catalogApi';

test('getProduct requests /api/products/<slug>, with the slug URL-encoded', async () => {
	let requestUrl = '';
	vi.stubGlobal('fetch', async (request: Request) => {
		requestUrl = request.url;
		return new Response(JSON.stringify({}));
	});
	await makeStore().dispatch(catalogApi.endpoints.getProduct.initiate('a slug/with spaces'));
	expect(new URL(requestUrl).pathname).toBe('/api/products/a%20slug%2Fwith%20spaces');
});
