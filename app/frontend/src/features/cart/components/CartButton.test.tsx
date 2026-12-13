import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { expect, test, vi } from 'vitest';
import { cartItem, mockCart } from '../../../test/mockApi';
import { renderRoute } from '../../../test/render';

async function openPanel(name = /^Cart/) {
	await userEvent.click(await screen.findByRole('button', { name }));
	return within(screen.getByRole('dialog', { name: 'My shopping cart' }));
}

test('the badge shows the count and is hidden for an empty cart', async () => {
	mockCart([cartItem({ quantity: 2 }), cartItem({ offer_id: 2, quantity: 1 })]);
	renderRoute('/');
	expect(await screen.findByRole('button', { name: 'Cart, 3 items' })).toHaveTextContent('3');
});

test('an empty cart has no badge, and its panel links to the Store', async () => {
	mockCart();
	const { router } = renderRoute('/');
	const panel = await openPanel();
	expect(screen.getByRole('button', { name: 'Cart' })).toHaveTextContent('');
	expect(await panel.findByText('Your cart is empty.')).toBeInTheDocument();

	await userEvent.click(panel.getByRole('link', { name: 'Go to the Store' }));
	expect(router.state.location.pathname).toBe('/store');
	expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
});

test('plus and minus change the quantity, within 1 and max_quantity', async () => {
	const writes = mockCart([cartItem({ max_quantity: 2 })]);
	renderRoute('/');
	const panel = await openPanel(/Cart, 1 item/);
	const minus = panel.getByRole('button', { name: 'Decrease quantity of Star Farm' });
	const plus = panel.getByRole('button', { name: 'Increase quantity of Star Farm' });
	expect(minus).toHaveAttribute('aria-disabled', 'true');
	await userEvent.click(minus);
	expect(writes).toEqual([]);

	await userEvent.click(plus);
	expect(await panel.findByText('€11.98', { selector: 'li p' })).toBeInTheDocument();
	expect(plus).toHaveAttribute('aria-disabled', 'true');
	expect(screen.getByRole('button', { name: 'Cart, 2 items' })).toBeInTheDocument();

	await userEvent.click(minus);
	expect(await panel.findByText('€5.99', { selector: 'li p' })).toBeInTheDocument();
	expect(writes.map((write) => write.body)).toEqual([{ quantity: 2 }, { quantity: 1 }]);
});

test('removing the last line shows the empty state and keeps focus in the panel', async () => {
	const writes = mockCart([cartItem()]);
	renderRoute('/');
	const panel = await openPanel(/Cart, 1 item/);
	await userEvent.click(panel.getByRole('button', { name: 'Remove Star Farm' }));

	expect(await panel.findByText('Your cart is empty.')).toBeInTheDocument();
	expect(panel.getByRole('heading', { name: 'My shopping cart' })).toHaveFocus();
	expect(writes).toEqual([{ method: 'DELETE', path: '/api/cart/items/1', body: undefined }]);
});

test('an unavailable line says so, and minus goes straight down to the stock', async () => {
	const writes = mockCart([
		cartItem({ quantity: 8, max_quantity: 3, available: false }),
		cartItem({ offer_id: 2, name: 'Gone Game', max_quantity: 0, available: false }),
	]);
	renderRoute('/');
	const panel = await openPanel();
	expect(await panel.findByText(/only 3 left/)).toBeInTheDocument();
	expect(panel.getByText(/sold out/)).toBeInTheDocument();
	expect(panel.getByRole('button', { name: 'Increase quantity of Gone Game' })).toHaveAttribute('aria-disabled', 'true');
	expect(panel.getByRole('button', { name: 'Decrease quantity of Gone Game' })).toHaveAttribute('aria-disabled', 'true');

	await userEvent.click(panel.getByRole('button', { name: 'Decrease quantity of Star Farm' }));
	expect(writes[0].body).toEqual({ quantity: 3 });
});

test.each([
	['quantity_limit', 'You cannot add more of this item.'],
	['out_of_stock', 'This item is out of stock.'],
	['cart_full', 'Your cart is full.'],
	['internal', 'Could not update the cart. Try again.'],
])('announces the %s error', async (code, message) => {
	mockCart([cartItem()], { failure: { status: 409, code } });
	renderRoute('/');
	const panel = await openPanel(/Cart, 1 item/);
	await userEvent.click(panel.getByRole('button', { name: 'Increase quantity of Star Farm' }));
	expect(await panel.findByRole('alert')).toHaveTextContent(message);
});

test('takes focus, and closes with the button or a backdrop click, returning focus', async () => {
	mockCart([cartItem()]);
	renderRoute('/');
	const icon = await screen.findByRole('button', { name: 'Cart, 1 item' });

	const panel = await openPanel();
	expect(panel.getByRole('button', { name: 'Close cart' })).toHaveFocus();
	await userEvent.click(panel.getByRole('button', { name: 'Close cart' }));
	expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
	expect(icon).toHaveFocus();

	await openPanel();
	await userEvent.click(screen.getByRole('dialog'));
	expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
	expect(icon).toHaveFocus();
});

test('a failed load offers a retry', async () => {
	let fail = true;
	vi.stubGlobal('fetch', async (request: Request) =>
		new URL(request.url).pathname === '/api/cart' && !fail
			? new Response(JSON.stringify({ items: [], count: 0, total_cents: 0, currency: 'EUR' }))
			: new Response('{}', { status: 500 }),
	);
	renderRoute('/');
	const panel = await openPanel();
	expect(await panel.findByRole('alert')).toHaveTextContent('Could not load your cart.');
	fail = false;
	await userEvent.click(panel.getByRole('button', { name: 'Try again' }));
	expect(await panel.findByText('Your cart is empty.')).toBeInTheDocument();
});
