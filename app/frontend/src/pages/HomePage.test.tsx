import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { expect, test, vi } from 'vitest';
import { banner, category, mockHome, product } from '../test/mockApi';
import { renderRoute } from '../test/render';

test('every block shows its own loading placeholder while fetching', () => {
	vi.stubGlobal('fetch', () => new Promise(() => {}));
	renderRoute('/');
	expect(document.querySelectorAll('.animate-pulse').length).toBeGreaterThan(1);
});

test('a block with no items renders nothing, with no heading, while the others still show', async () => {
	mockHome({ genres: [], bestSellers: () => [product({ slug: 'best', name: 'Best Seller' })] });
	renderRoute('/');

	expect(await screen.findByRole('heading', { name: 'Recommended for you' })).toBeInTheDocument();
	expect(screen.queryByRole('heading', { name: 'Browse by genre' })).not.toBeInTheDocument();
});

test('one failing block shows its own error and retry, without affecting the others, D87', async () => {
	let bannersFail = true;
	const json = (body: unknown, status = 200) =>
		new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } });
	vi.stubGlobal('fetch', async (request: Request) => {
		const url = new URL(request.url);
		if (url.pathname === '/api/filters') return json({});
		if (url.pathname === '/healthz') return json({ status: 'ok', db: 'ok' });
		if (url.pathname === '/api/home/banners') return bannersFail ? json({}, 500) : json({ items: [banner()] });
		if (url.pathname === '/api/home/categories') return json({ items: [category()] });
		if (url.pathname === '/api/home/genres') return json({ items: [{ value: 'RPG', count: 1 }] });
		if (url.pathname === '/api/home/best-sellers') return json({ items: [product({ slug: 'best', name: 'Best Seller' })] });
		if (url.pathname === '/api/home/popular') return json({ items: [product({ slug: 'pop', name: 'Popular Game' })] });
		return json({}, 404);
	});
	renderRoute('/');

	expect(await screen.findByRole('alert')).toHaveTextContent('Could not load this block.');
	expect(await screen.findByRole('heading', { name: 'Recommended for you' })).toBeInTheDocument();
	expect(screen.getAllByText('Best Seller').length).toBeGreaterThan(0);

	bannersFail = false;
	await userEvent.click(screen.getByRole('button', { name: 'Try again' }));

	expect(await screen.findByRole('link', { name: 'Top Steam deals' })).toBeInTheDocument();
});
