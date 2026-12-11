import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { expect, test, vi } from 'vitest';
import { mockApi, productDetail } from '../test/mockApi';
import { renderRoute } from '../test/render';

test('shows a loading placeholder while fetching', () => {
	vi.stubGlobal('fetch', () => new Promise(() => {}));
	renderRoute('/products/star-farm');
	expect(document.querySelector('.animate-pulse')).toBeInTheDocument();
});

test('shows the product and its offers on success', async () => {
	mockApi(undefined, () => productDetail());
	renderRoute('/products/star-farm');
	expect(await screen.findByRole('heading', { name: 'Star Farm' })).toBeInTheDocument();
	expect(screen.getByText('KeyVault')).toBeInTheDocument();
});

test('shows "Product not found" for an unknown slug, with a link back to the store', async () => {
	mockApi(undefined, () => 404);
	renderRoute('/products/no-such-product');
	expect(await screen.findByText('Product not found')).toBeInTheDocument();
	expect(screen.getByRole('link', { name: /store/i })).toHaveAttribute('href', '/store');
});

test('shows an error and retries', async () => {
	let fail = true;
	mockApi(undefined, () => (fail ? 500 : productDetail()));
	renderRoute('/products/star-farm');

	expect(await screen.findByRole('alert')).toHaveTextContent('Product could not be loaded.');
	fail = false;
	await userEvent.click(screen.getByRole('button', { name: 'Try again' }));
	expect(await screen.findByRole('heading', { name: 'Star Farm' })).toBeInTheDocument();
});
