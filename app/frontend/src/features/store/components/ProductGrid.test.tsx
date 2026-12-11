import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { expect, test, vi } from 'vitest';
import { mockApi, page, product } from '../../../test/mockApi';
import { renderRoute } from '../../../test/render';

test('shows skeletons while loading', () => {
	vi.stubGlobal('fetch', () => new Promise(() => {}));
	renderRoute('/store');
	expect(screen.getByRole('status', { name: 'Loading products' })).toBeInTheDocument();
});

test('shows an error and tries again', async () => {
	let fail = true;
	mockApi(() => (fail ? 500 : page([product()])));
	renderRoute('/store');

	expect(await screen.findByRole('alert')).toHaveTextContent('Products could not be loaded');
	fail = false;
	await userEvent.click(screen.getByRole('button', { name: 'Try again' }));
	expect(await screen.findByRole('heading', { name: 'Star Farm' })).toBeInTheDocument();
});

test('shows the empty state and clears the filters', async () => {
	mockApi((url) => page(url.search ? [] : [product()]));
	const { router } = renderRoute('/store?genre=RPG');

	expect(await screen.findByText('No products match these filters')).toBeInTheDocument();
	await userEvent.click(screen.getByRole('button', { name: 'Clear filters' }));
	expect(router.state.location.search).toBe('');
	expect(await screen.findByRole('heading', { name: 'Star Farm' })).toBeInTheDocument();
});
