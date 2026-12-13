import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { expect, test, vi } from 'vitest';
import { cartItem, mockCart, mockShop, user } from '../test/mockApi';
import { renderRoute } from '../test/render';

test('shows the three methods, the summary and no card fields; Pay waits for a method', async () => {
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
	expect(screen.getByRole('button', { name: 'Pay' })).toBeEnabled();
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

const pay = () => screen.getByRole('button', { name: 'Pay' });
const choose = async (name: string) => userEvent.click(await screen.findByRole('radio', { name }));

test('paying with the test card goes to the keys, not back to the cart', async () => {
	const { writes } = mockShop({ items: [cartItem({ quantity: 2 })] });
	const { router } = renderRoute('/payment');
	const visited: string[] = [];
	router.subscribe((state) => visited.push(state.location.pathname));

	await choose('Credit or debit card');
	expect(screen.getByRole('radio', { name: 'Test card: payment succeeds' })).toBeChecked();
	expect(screen.queryByRole('textbox')).not.toBeInTheDocument();
	await userEvent.click(pay());

	expect(await screen.findByRole('heading', { name: 'Get your product' })).toBeInTheDocument();
	expect(router.state.location.pathname).toBe('/orders/8/keys');
	expect(visited).not.toContain('/checkout');
	expect(writes).toEqual([{ path: '/api/checkout', body: { method: 'card', test_card: 'success', expected_total_cents: 1198 } }]);
});

test('PayPal sends no test card', async () => {
	const { writes } = mockShop({ items: [cartItem()] });
	const { router } = renderRoute('/payment');
	await choose('PayPal');
	await userEvent.click(pay());
	await expect.poll(() => router.state.location.pathname).toBe('/orders/8/keys');
	expect(writes[0].body).toEqual({ method: 'paypal', expected_total_cents: 599 });
});

test('a declined card is announced and the page stays', async () => {
	const { writes } = mockShop({ items: [cartItem()], failure: { status: 402, code: 'payment_declined' } });
	const { router } = renderRoute('/payment');
	await choose('Credit or debit card');
	await userEvent.click(screen.getByRole('radio', { name: 'Test card: payment is declined' }));
	await userEvent.click(pay());

	expect(await screen.findByRole('alert')).toHaveTextContent('The payment was declined.');
	expect(router.state.location.pathname).toBe('/payment');
	expect(writes[0].body).toMatchObject({ test_card: 'declined' });

	// Choosing again clears the message.
	await userEvent.click(screen.getByRole('radio', { name: 'PayPal' }));
	expect(screen.queryByRole('alert')).not.toBeInTheDocument();
});

test('a changed cart is read again and the change announced', async () => {
	const { reads } = mockShop({
		items: [cartItem()],
		failure: { status: 409, code: 'cart_changed' },
		itemsAfterFailure: [cartItem({ price_cents: 799 })],
	});
	const { router } = renderRoute('/payment');
	await choose('Bank transfer');
	await userEvent.click(pay());

	expect(await screen.findByRole('alert')).toHaveTextContent('nothing was paid');
	await expect.poll(() => screen.getByText('Total:').textContent).toBe('Total:€7.99');
	expect(reads.filter((path) => path === '/api/cart')).toHaveLength(2);
	expect(router.state.location.pathname).toBe('/payment');
});

test('an emptied cart after cart_empty keeps the message and disables Pay', async () => {
	mockShop({ items: [cartItem()], failure: { status: 409, code: 'cart_empty' }, itemsAfterFailure: [] });
	const { router } = renderRoute('/payment');
	await choose('PayPal');
	await userEvent.click(pay());

	expect(await screen.findByRole('alert')).toHaveTextContent('nothing was paid');
	await expect.poll(() => screen.getByText('Total:').textContent).toBe('Total:€0.00');
	expect(pay()).toBeDisabled();
	expect(router.state.location.pathname).toBe('/payment');
});

test('Pay is disabled when no line is available', async () => {
	mockShop({ items: [cartItem({ available: false, max_quantity: 0 })] });
	renderRoute('/payment');
	await choose('PayPal');
	expect(pay()).toBeDisabled();
});
