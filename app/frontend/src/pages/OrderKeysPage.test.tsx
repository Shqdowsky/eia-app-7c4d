import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { expect, test } from 'vitest';
import { mockShop, order, orderItem } from '../test/mockApi';
import { renderRoute } from '../test/render';

test('shows every key with its product, on step 3', async () => {
	mockShop({ orders: [order({ items: [orderItem(), orderItem({ name: 'Gift Card', platform: '', keys: ['DEMO-AAAAA-BBBBB-CCCCC'] })] })] });
	renderRoute('/orders/7/keys');

	expect(await screen.findByRole('heading', { name: 'Star Farm' })).toBeInTheDocument();
	expect(screen.getByRole('heading', { name: 'Get your product' })).toBeInTheDocument();
	for (const key of ['DEMO-1A2B3-4C5D6-7E8F9', 'DEMO-0F1E2-D3C4B-5A697', 'DEMO-AAAAA-BBBBB-CCCCC']) {
		expect(screen.getByText(key)).toBeInTheDocument();
	}
	expect(screen.getAllByText('Digital key')).toHaveLength(2);
	// The second product has no platform.
	expect(screen.getAllByText('Platform')).toHaveLength(1);
	expect(screen.getByText('Get your product', { selector: 'li span span, li span' }).closest('li')).toHaveAttribute('aria-current', 'step');
	const steps = screen.getByRole('list', { name: 'Checkout steps' });
	expect(within(steps).queryByRole('link')).not.toBeInTheDocument();
	expect(screen.getByRole('link', { name: 'My orders' })).toHaveAttribute('href', '/orders');
});

test('copying a key puts it on the clipboard and says "Copied"', async () => {
	const events = userEvent.setup();
	mockShop({ orders: [order()] });
	renderRoute('/orders/7/keys');

	await events.click(await screen.findByRole('button', { name: 'Copy key DEMO-0F1E2-D3C4B-5A697' }));

	expect(await navigator.clipboard.readText()).toBe('DEMO-0F1E2-D3C4B-5A697');
	expect(screen.getByText('Copied')).toHaveAttribute('role', 'status');
});

test('an unknown order is not found', async () => {
	mockShop();
	renderRoute('/orders/999/keys');
	expect(await screen.findByText('Order not found')).toBeInTheDocument();
});

test('a failed load offers a retry', async () => {
	mockShop({ ordersStatus: 500 });
	renderRoute('/orders/7/keys');
	expect(await screen.findByRole('button', { name: 'Try again' })).toBeInTheDocument();
});

test('a signed-out visitor goes to log in', async () => {
	mockShop({ signedIn: false });
	const { router } = renderRoute('/orders/7/keys');
	await expect.poll(() => router.state.location.pathname).toBe('/login');
});
