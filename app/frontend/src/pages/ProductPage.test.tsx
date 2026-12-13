import { act, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { expect, test, vi } from 'vitest';
import { cartItem, mockApi, mockCart, productDetail } from '../test/mockApi';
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

test('Add to cart adds the best offer and says so in a pop-up', async () => {
	const writes = mockCart();
	const { router } = renderRoute('/products/star-farm');
	const button = await screen.findByRole('button', { name: 'Add to cart' });
	await userEvent.click(button);

	const popup = await screen.findByRole('dialog', { name: 'Added to cart' });
	await expect.poll(() => popup.textContent).toContain('You have 1 item in your cart');
	expect(within(popup).getByRole('link', { name: 'View cart' })).toHaveAttribute('href', '/checkout');
	expect(writes).toEqual([{ method: 'POST', path: '/api/cart/items', body: { offer_id: 1 } }]);
	expect(router.state.location.pathname).toBe('/products/star-farm');

	await userEvent.click(within(popup).getByRole('button', { name: 'Continue shopping' }));
	expect(popup).not.toBeInTheDocument();
	expect(button).toHaveFocus();
});

test('Buy now adds the offer and goes to the cart', async () => {
	const writes = mockCart();
	const { router } = renderRoute('/products/star-farm');
	await userEvent.click((await screen.findAllByRole('button', { name: 'Buy now' }))[0]);
	await expect.poll(() => router.state.location.pathname).toBe('/checkout');
	expect(writes.map((write) => write.body)).toEqual([{ offer_id: 1 }]);
});

test('Buy now goes to the cart even at the quantity limit', async () => {
	mockCart([cartItem({ quantity: 10 })], { failure: { status: 409, code: 'quantity_limit' } });
	const { router } = renderRoute('/products/star-farm');
	await userEvent.click((await screen.findAllByRole('button', { name: 'Buy now' }))[0]);
	await expect.poll(() => router.state.location.pathname).toBe('/checkout');
});

test('a failed add is announced, and the warning goes away by itself', async () => {
	vi.useFakeTimers({ shouldAdvanceTime: true });
	mockCart([], { failure: { status: 409, code: 'out_of_stock' } });
	renderRoute('/products/star-farm');
	await userEvent.click(await screen.findByRole('button', { name: 'Add to cart' }));
	expect(await screen.findByRole('alert')).toHaveTextContent('This item is out of stock.');
	expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
	await act(() => vi.advanceTimersByTimeAsync(2000));
	expect(screen.queryByRole('alert')).not.toBeInTheDocument();
	vi.useRealTimers();
});
