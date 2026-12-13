import { expect, test } from 'vitest';
import { makeStore } from '../store/store';
import { cartItem, mockCart } from '../test/mockApi';
import { api } from './api';

const credentials = { email: 'ada@example.com', password: 'password1' };

function watchCart() {
	const store = makeStore();
	store.dispatch(api.endpoints.getCart.initiate());
	const items = () => api.endpoints.getCart.select()(store.getState()).data?.items.map((item) => item.offer_id);
	return { store, items };
}

test('the cart writes send their bodies and the answer replaces the cached cart', async () => {
	const writes = mockCart();
	const { store, items } = watchCart();
	await expect.poll(items).toEqual([]);

	await store.dispatch(api.endpoints.addCartItem.initiate(31));
	await expect.poll(items).toEqual([31]);
	await store.dispatch(api.endpoints.setCartQuantity.initiate({ offerId: 31, quantity: 3 }));
	await expect.poll(() => api.endpoints.getCart.select()(store.getState()).data?.count).toBe(3);
	await store.dispatch(api.endpoints.removeCartItem.initiate(31));
	await expect.poll(items).toEqual([]);

	expect(writes).toEqual([
		{ method: 'POST', path: '/api/cart/items', body: { offer_id: 31 } },
		{ method: 'PATCH', path: '/api/cart/items/31', body: { quantity: 3 } },
		{ method: 'DELETE', path: '/api/cart/items/31', body: undefined },
	]);
});

test.each(['login', 'register'] as const)('after %s the cart is read again', async (endpoint) => {
	mockCart([cartItem()]);
	const { store, items } = watchCart();
	await expect.poll(items).toEqual([1]);

	await store.dispatch(api.endpoints[endpoint].initiate(credentials));
	await expect.poll(items).toEqual([1, 99]);
});

test('after log out the cart is empty', async () => {
	mockCart([cartItem()], { signedIn: true });
	const { store, items } = watchCart();
	await expect.poll(items).toEqual([1]);

	await store.dispatch(api.endpoints.logout.initiate());
	// Log out drops the whole cache; the next read gets the guest's cart.
	await store.dispatch(api.endpoints.getCart.initiate(undefined, { forceRefetch: true }));
	expect(items()).toEqual([]);
});
