import { expect, test } from 'vitest';
import { makeStore } from '../../../store/store';
import { mockAuth, user } from '../../../test/mockApi';
import { authApi } from './authApi';

const credentials = { email: user.email, password: 'long enough' };

test('register and login post the credentials and store the user', async () => {
	for (const name of ['register', 'login'] as const) {
		const posts = mockAuth();
		const store = makeStore();
		await store.dispatch(authApi.endpoints[name].initiate(credentials)).unwrap();
		expect(posts).toEqual([{ path: `/api/auth/${name}`, body: credentials }]);
		await expect.poll(() => authApi.endpoints.getMe.select()(store.getState()).data).toEqual(user);
	}
});

test('logout drops the cached user, and getMe then says 401', async () => {
	const posts = mockAuth({ signedIn: true });
	const store = makeStore();
	await store.dispatch(authApi.endpoints.getMe.initiate()).unwrap();

	await store.dispatch(authApi.endpoints.logout.initiate()).unwrap();

	await expect.poll(() => authApi.endpoints.getMe.select()(store.getState()).data).toBeUndefined();
	expect(posts).toEqual([{ path: '/api/auth/logout', body: undefined }]);
	const again = await store.dispatch(authApi.endpoints.getMe.initiate());
	expect(again.error).toMatchObject({ status: 401 });
});
