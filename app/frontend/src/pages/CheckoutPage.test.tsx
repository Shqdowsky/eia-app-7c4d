import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { expect, test } from 'vitest';
import { cartItem, mockCart } from '../test/mockApi';
import { renderRoute } from '../test/render';

test('a filled cart shows the lines, the summary and the step header', async () => {
	mockCart([cartItem({ quantity: 2 })]);
	const { router } = renderRoute('/checkout');

	expect(await screen.findByRole('heading', { name: 'My cart' })).toBeInTheDocument();
	expect(screen.getByText('Sold by KeyVault')).toBeInTheDocument();
	expect(screen.getByText('2 products')).toHaveTextContent('€11.98');
	expect(screen.getByText('Total:')).toHaveTextContent('€11.98');
	expect(screen.getByText('Cart', { selector: 'li span' }).closest('li')).toHaveAttribute('aria-current', 'step');
	// No site header here.
	expect(screen.queryByRole('button', { name: /^Cart,/ })).not.toBeInTheDocument();

	await userEvent.click(screen.getByRole('link', { name: 'Proceed to checkout' }));
	// A guest has to sign in to pay.
	await expect.poll(() => router.state.location.pathname).toBe('/login');
});

test('an empty cart links to the Store and has no summary', async () => {
	mockCart();
	renderRoute('/checkout');
	expect(await screen.findByText('Your cart is empty.')).toBeInTheDocument();
	expect(screen.getByRole('link', { name: 'Go to the Store' })).toHaveAttribute('href', '/store');
	expect(screen.queryByRole('heading', { name: 'Summary' })).not.toBeInTheDocument();
});

test('checkout is disabled when no line is available', async () => {
	mockCart([cartItem({ max_quantity: 0, available: false })]);
	renderRoute('/checkout');
	expect(await screen.findByRole('button', { name: 'Proceed to checkout' })).toBeDisabled();
});

test('removing the last line empties the page and keeps focus on the heading', async () => {
	mockCart([cartItem()]);
	renderRoute('/checkout');
	await userEvent.click(await screen.findByRole('button', { name: 'Remove Star Farm' }));
	expect(await screen.findByText('Your cart is empty.')).toBeInTheDocument();
	expect(screen.getByRole('heading', { name: 'My cart' })).toHaveFocus();
});
