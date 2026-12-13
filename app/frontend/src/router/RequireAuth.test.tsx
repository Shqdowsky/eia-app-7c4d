import { screen } from '@testing-library/react';
import { expect, test, vi } from 'vitest';
import { mockAuth } from '../test/mockApi';
import { renderRoute } from '../test/render';

test.each(['/payment', '/orders'])('a signed-out visitor of %s goes to log in with ref', async (path) => {
	mockAuth();
	const { router } = renderRoute(path);
	await expect.poll(() => router.state.location.pathname).toBe('/login');
	expect(router.state.location.search).toBe(`?ref=${encodeURIComponent(path)}`);
});

test('does not redirect while getMe is loading', () => {
	vi.stubGlobal('fetch', () => new Promise<Response>(() => {}));
	const { router } = renderRoute('/payment');
	expect(screen.getByText('Loading…')).toBeInTheDocument();
	expect(router.state.location.pathname).toBe('/payment');
});

test('a failed check offers a retry instead of redirecting', async () => {
	vi.stubGlobal('fetch', async () => new Response('{}', { status: 500 }));
	const { router } = renderRoute('/orders');
	expect(await screen.findByRole('button', { name: 'Try again' })).toBeInTheDocument();
	expect(router.state.location.pathname).toBe('/orders');
});

test('a signed-in visitor sees the page', async () => {
	mockAuth({ signedIn: true });
	renderRoute('/orders');
	expect(await screen.findByRole('heading', { name: 'Orders' })).toBeInTheDocument();
});
