import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { expect, test, vi } from 'vitest';
import { cartItem, mockCart, user } from '../test/mockApi';
import { renderRoute } from '../test/render';

test('shows the three methods, the summary and a disabled Pay button, and no card fields', async () => {
	mockCart([cartItem({ quantity: 2 })], { signedIn: true });
	renderRoute('/payment');

	expect(await screen.findByText('Sold by KeyVault')).toBeInTheDocument();
	for (const name of ['Credit or debit card', 'PayPal', 'Bank transfer']) {
		expect(screen.getByRole('radio', { name })).not.toBeChecked();
	}
	expect(screen.getByText('Sub-total')).toHaveTextContent('€11.98');
	expect(screen.getByText('Total:')).toHaveTextContent('€11.98');
	expect(screen.getByRole('button', { name: 'Pay' })).toBeDisabled();
	expect(screen.getByText('Demo site, not the real Eneba. No payment is taken.')).toBeInTheDocument();
	expect(screen.getByText('Payment', { selector: 'li span' }).closest('li')).toHaveAttribute('aria-current', 'step');
	expect(screen.queryByRole('textbox')).not.toBeInTheDocument();

	await userEvent.click(screen.getByRole('radio', { name: 'PayPal' }));
	expect(screen.getByRole('radio', { name: 'PayPal' })).toBeChecked();
});

test('an empty cart goes to /checkout', async () => {
	mockCart([], { signedIn: true });
	const { router } = renderRoute('/payment');
	await expect.poll(() => router.state.location.pathname).toBe('/checkout');
});

test('the header steps move between the cart and the payment page', async () => {
	mockCart([cartItem()], { signedIn: true });
	const { router } = renderRoute('/payment');

	await userEvent.click(await screen.findByRole('link', { name: /^Cart.*\(done\)$/ }));
	expect(router.state.location.pathname).toBe('/checkout');
	await userEvent.click(screen.getByRole('link', { name: 'Payment' }));
	expect(router.state.location.pathname).toBe('/payment');
});

test('does not redirect while the cart is loading', async () => {
	vi.stubGlobal('fetch', async (request: Request) =>
		new URL(request.url).pathname === '/api/me' ? new Response(JSON.stringify(user)) : new Promise<Response>(() => {}),
	);
	const { router } = renderRoute('/payment');
	expect(await screen.findByText('Loading your cart…')).toBeInTheDocument();
	expect(router.state.location.pathname).toBe('/payment');
});
