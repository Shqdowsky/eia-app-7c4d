import { afterEach, beforeEach, expect, test, vi } from 'vitest';
import { api } from '../api/base';
import { cartApi } from '../features/cart';
import { ordersApi } from '../features/orders';
import { authApi } from '../features/auth';
import { cartItem, mockShop, order } from '../test/mockApi';
import { makeStore } from './store';

class FakeSocket {
	static all: FakeSocket[] = [];
	url: string;
	closed = false;
	onopen: (() => void) | null = null;
	onmessage: ((event: { data: string }) => void) | null = null;
	onclose: (() => void) | null = null;
	constructor(url: string) {
		this.url = url;
		FakeSocket.all.push(this);
	}
	close() {
		this.closed = true;
		this.onclose?.();
	}
}

beforeEach(() => {
	FakeSocket.all = [];
	vi.stubGlobal('WebSocket', FakeSocket);
});
afterEach(() => void vi.useRealTimers());

async function signedInStore() {
	const { reads } = mockShop({ items: [cartItem()], orders: [order()] });
	const store = makeStore();
	store.dispatch(cartApi.endpoints.getCart.initiate());
	store.dispatch(ordersApi.endpoints.getOrders.initiate());
	store.dispatch(authApi.endpoints.getMe.initiate());
	await expect.poll(() => FakeSocket.all.length).toBe(1);
	const count = (path: string) => reads.filter((read) => read === path).length;
	await expect.poll(() => [count('/api/cart'), count('/api/orders')]).toEqual([1, 1]);
	// Both reads must be answered, or an invalidation would not start a second one.
	await Promise.all(store.dispatch(api.util.getRunningQueriesThunk()));
	const counts = () => [count('/api/cart'), count('/api/orders')];
	return { store, counts };
}

test('a signed-out visitor gets no socket', async () => {
	mockShop({ signedIn: false });
	const store = makeStore();
	await store.dispatch(authApi.endpoints.getMe.initiate());
	expect(FakeSocket.all).toHaveLength(0);
});

test('each event reads its own data again', async () => {
	const { counts } = await signedInStore();
	const [socket] = FakeSocket.all;
	expect(socket.url).toBe(`ws://${location.host}/ws`);

	socket.onmessage!({ data: '{"type":"cart.invalidated"}' });
	await expect.poll(counts).toEqual([2, 1]);
	socket.onmessage!({ data: '{"type":"orders.invalidated"}' });
	await expect.poll(counts).toEqual([2, 2]);
	socket.onmessage!({ data: 'not json' });
	socket.onmessage!({ data: '{"type":"other"}' });
	expect(counts()).toEqual([2, 2]);
});

test('reconnects with a growing delay and reads both again after each connection', async () => {
	const { counts } = await signedInStore();
	vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] });

	FakeSocket.all[0].onclose!();
	vi.advanceTimersByTime(999);
	expect(FakeSocket.all).toHaveLength(1);
	vi.advanceTimersByTime(1);
	expect(FakeSocket.all).toHaveLength(2);

	// Failed again, so the next wait is twice as long.
	FakeSocket.all[1].onclose!();
	vi.advanceTimersByTime(1999);
	expect(FakeSocket.all).toHaveLength(2);
	vi.advanceTimersByTime(1);
	expect(FakeSocket.all).toHaveLength(3);

	vi.useRealTimers();
	FakeSocket.all[2].onopen!();
	await expect.poll(counts).toEqual([2, 2]);
});

test('log out closes the socket for good', async () => {
	const { store } = await signedInStore();
	vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'], shouldAdvanceTime: true });
	// A reconnect is waiting when the user logs out.
	FakeSocket.all[0].onclose!();

	await store.dispatch(authApi.endpoints.logout.initiate());
	await vi.advanceTimersByTimeAsync(60_000);

	expect(FakeSocket.all).toHaveLength(1);
});

test('log out closes an open socket', async () => {
	const { store } = await signedInStore();
	await store.dispatch(authApi.endpoints.logout.initiate());
	expect(FakeSocket.all[0].closed).toBe(true);
	expect(FakeSocket.all).toHaveLength(1);
});
