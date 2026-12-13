import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { expect, test } from 'vitest';
import { mockShop, order } from '../test/mockApi';
import { renderRoute } from '../test/render';

test('shows the products, the payment and the total, and no keys', async () => {
	mockShop({ orders: [order()] });
	const { router } = renderRoute('/orders/7');

	const products = await screen.findByRole('region', { name: 'Ordered products' });
	for (const text of ['Star Farm', '€5.99 × 2', 'Vendor: KeyVault', 'Order fulfilled']) {
		expect(products).toHaveTextContent(text);
	}
	const payment = screen.getByRole('region', { name: 'Payment details' });
	expect(payment).toHaveTextContent('Payment complete');
	expect(payment).toHaveTextContent('Payment method: Credit or debit card');
	expect(payment).toHaveTextContent('Payment date: 13/12/2026');
	expect(screen.getByRole('region', { name: 'Order summary' })).toHaveTextContent('Total amount:€11.98');
	expect(document.body).not.toHaveTextContent('DEMO-');

	const link = within(products).getByRole('link', { name: 'View key for Star Farm' });
	expect(link).toHaveAttribute('href', '/orders/7/keys');
	await userEvent.click(link);
	expect(router.state.location.pathname).toBe('/orders/7/keys');
});

test('an unknown order is not found', async () => {
	mockShop();
	renderRoute('/orders/999');
	expect(await screen.findByText('Order not found')).toBeInTheDocument();
});
