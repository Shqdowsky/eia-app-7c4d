import { expect, test } from 'vitest';
import { makeStore } from '../../../store/store';
import { cartItem, mockShop, order } from '../../../test/mockApi';
import { cartApi } from '../../cart';
import { ordersApi } from './ordersApi';
import { authApi } from '../../auth';

function watch() {
	const store = makeStore();
	store.dispatch(cartApi.endpoints.getCart.initiate());
	store.dispatch(ordersApi.endpoints.getOrders.initiate());
	const cartCount = () => cartApi.endpoints.getCart.select()(store.getState()).data?.count;
	const orderIds = () => ordersApi.endpoints.getOrders.select()(store.getState()).data?.items.map((item) => item.id);
	return { store, cartCount, orderIds };
}

test('checkout sends its body, then the cart and the orders are read again', async () => {
	const { writes } = mockShop({ items: [cartItem()], orders: [order()] });
	const { store, cartCount, orderIds } = watch();
	await expect.poll(cartCount).toBe(1);
	await expect.poll(orderIds).toEqual([7]);

	const body = { method: 'card', test_card: 'success', expected_total_cents: 599 } as const;
	await store.dispatch(ordersApi.endpoints.checkout.initiate(body));

	expect(writes).toEqual([{ path: '/api/checkout', body }]);
	await expect.poll(cartCount).toBe(0);
	await expect.poll(orderIds).toEqual([8, 7]);
});

test('log out empties the cart and the orders', async () => {
	mockShop({ items: [cartItem()], orders: [order()] });
	const { store, cartCount, orderIds } = watch();
	await expect.poll(cartCount).toBe(1);
	await expect.poll(orderIds).toEqual([7]);

	await store.dispatch(authApi.endpoints.logout.initiate());

	expect(cartCount()).toBeUndefined();
	expect(orderIds()).toBeUndefined();
});

test('getOrder asks for one order', async () => {
	const { reads } = mockShop({ orders: [order()] });
	const store = makeStore();
	const result = await store.dispatch(ordersApi.endpoints.getOrder.initiate('7'));
	expect(result.data?.id).toBe(7);
	expect(reads).toContain('/api/orders/7');
});
