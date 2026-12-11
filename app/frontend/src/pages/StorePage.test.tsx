import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { expect, test, vi } from 'vitest';
import { mockApi, page, product } from '../test/mockApi';
import { renderRoute } from '../test/render';

test('a text search shows the chip, sends q to the products and the filters, and can be removed', async () => {
	const requests = mockApi(() => page([product({ name: 'The Witcher 3' })]));
	const calls: URL[] = [];
	const api = fetch;
	vi.stubGlobal('fetch', (request: Request) => {
		calls.push(new URL(request.url));
		return api(request);
	});
	const { router } = renderRoute('/store?q=wtcher&platform=Steam');
	expect(await screen.findByRole('link', { name: 'The Witcher 3' })).toBeInTheDocument();
	expect(screen.getByText('Text:').parentElement).toHaveTextContent('Text: wtcher');
	expect(screen.getByRole('combobox', { name: 'Search games and products' })).toHaveValue('wtcher');
	expect(screen.getByRole('combobox', { name: 'Sort by' })).toHaveValue('relevance');
	expect(requests.some((url) => url.pathname === '/api/products' && url.searchParams.get('q') === 'wtcher')).toBe(true);
	expect(calls.some((url) => url.pathname === '/api/filters' && url.searchParams.get('q') === 'wtcher')).toBe(true);

	await userEvent.click(screen.getByRole('button', { name: 'Remove text filter' }));
	expect(router.state.location.search).toBe('?platform=Steam');
	expect(screen.queryByText('Text:')).not.toBeInTheDocument();
});

test('Clear all next to the chip drops the text and the filters', async () => {
	mockApi();
	const { router } = renderRoute('/store?q=star&platform=Steam&sort=newest');
	await screen.findByRole('link', { name: 'Star Farm' });
	await userEvent.click(within(screen.getByRole('group', { name: 'Chosen filters' })).getByRole('button', { name: 'Clear all' }));
	expect(router.state.location.search).toBe('');
});

test('relevance is only offered with a text search', async () => {
	mockApi();
	renderRoute('/store');
	await screen.findByRole('link', { name: 'Star Farm' });
	expect(screen.queryByRole('option', { name: 'Relevance' })).not.toBeInTheDocument();
});

test('the page change keeps the text', async () => {
	vi.stubGlobal('scrollTo', vi.fn());
	mockApi(() => ({ ...page([product()], 60), page_size: 24 }));
	const { router } = renderRoute('/store?q=star');
	await screen.findByRole('link', { name: 'Star Farm' });
	await userEvent.click(screen.getByRole('button', { name: /next/i }));
	await waitFor(() => expect(router.state.location.search).toBe('?q=star&page=2'));
});

test('a text with no match shows the not-found block, hides the sidebar and offers the popular products', async () => {
	mockApi(() => page([], 0));
	const { router } = renderRoute('/store?q=zzz');
	expect(await screen.findByText('Sorry, we could not find any match to:')).toBeInTheDocument();
	expect(screen.getByText('zzz', { selector: 'p' })).toBeInTheDocument();
	expect(screen.getByText(/try different keywords/)).toBeInTheDocument();
	expect(screen.queryByRole('complementary', { name: 'Filters' })).not.toBeInTheDocument();

	await userEvent.click(screen.getByRole('link', { name: 'View popular products' }));
	expect(router.state.location.pathname).toBe('/store');
	expect(router.state.location.search).toBe('');
});

test('with filters set, a text with no match keeps the sidebar', async () => {
	mockApi(() => page([], 0));
	renderRoute('/store?q=zzz&platform=Steam');
	expect(await screen.findByText('Sorry, we could not find any match to:')).toBeInTheDocument();
	expect(screen.getByRole('complementary', { name: 'Filters' })).toBeInTheDocument();
});

test('every chosen filter is a chip that removes only itself', async () => {
	const { router } = renderRoute('/store?q=star&platform=Steam&platform=Xbox&genre=RPG&price_min=500&price_max=2000');
	const chips = within(await screen.findByRole('list', { name: 'Active filters' }));
	expect(chips.getAllByRole('listitem').map((item) => item.textContent)).toEqual([
		'Text: star✕',
		'Platform: Steam✕',
		'Platform: Xbox✕',
		'Genre: RPG✕',
		'Price: €5.00 - €20.00✕',
	]);
	await userEvent.click(chips.getByRole('button', { name: 'Remove Platform Steam' }));
	expect(router.state.location.search).toBe('?q=star&platform=Xbox&genre=RPG&price_min=500&price_max=2000');
	await userEvent.click(chips.getByRole('button', { name: 'Remove Price filter' }));
	expect(router.state.location.search).toBe('?q=star&platform=Xbox&genre=RPG');
});

test('no chips without a text or filters', async () => {
	mockApi();
	renderRoute('/store');
	await screen.findByRole('link', { name: 'Star Farm' });
	expect(screen.queryByRole('group', { name: 'Chosen filters' })).not.toBeInTheDocument();
});
