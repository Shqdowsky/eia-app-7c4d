import { expect, test } from 'vitest';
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
