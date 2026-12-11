import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, expect, test, vi } from 'vitest';
import { mockApi, page, product } from '../../../test/mockApi';
import { renderRoute } from '../../../test/render';

const scrollTo = vi.fn();

beforeEach(() => {
	scrollTo.mockClear();
	vi.stubGlobal('scrollTo', scrollTo);
});

// 100 products make 5 pages.
const fivePages = () => mockApi(() => page([product()], 100));

test('changes the page, scrolls to the top and disables the ends', async () => {
	const requests = fivePages();
	const { router } = renderRoute('/store');

	expect(await screen.findByText('100 products')).toBeInTheDocument();
	expect(screen.getByRole('button', { name: 'Previous' })).toBeDisabled();
	expect(screen.getByRole('button', { name: 'Page 1' })).toHaveAttribute('aria-current', 'page');

	await userEvent.click(screen.getByRole('button', { name: 'Next' }));
	expect(router.state.location.search).toBe('?page=2');
	expect(scrollTo).toHaveBeenCalledWith(0, 0);
	await waitFor(() => expect(requests.at(-1)?.search).toBe('?page=2'));

	await userEvent.click(screen.getByRole('button', { name: 'Page 5' }));
	expect(screen.getByRole('button', { name: 'Next' })).toBeDisabled();
});

test('a sort change updates the URL and goes back to page 1', async () => {
	const requests = fivePages();
	const { router } = renderRoute('/store?page=3');

	await userEvent.selectOptions(screen.getByRole('combobox', { name: 'Sort by' }), 'Price: low to high');
	expect(router.state.location.search).toBe('?sort=price_asc');
	await waitFor(() => expect(requests.at(-1)?.search).toBe('?sort=price_asc'));
});

test('a page past the end goes to the last page, replacing the history entry', async () => {
	mockApi((url) => page(url.searchParams.get('page') === '9' ? [] : [product()], 50));
	const { router } = renderRoute('/store?page=9');

	await waitFor(() => expect(router.state.location.search).toBe('?page=3'));
	expect(router.state.historyAction).toBe('REPLACE');
	expect(await screen.findByRole('heading', { name: 'Star Farm' })).toBeInTheDocument();
});
