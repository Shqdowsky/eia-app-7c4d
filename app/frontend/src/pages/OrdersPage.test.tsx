import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { expect, test } from 'vitest';
import { mockShop, order, orderItem } from '../test/mockApi';
import { renderRoute } from '../test/render';

const orders = [
	order({ id: 12, method: 'paypal', items: [orderItem(), orderItem({ name: 'Other' }), orderItem({ name: 'Third' })] }),
	order({ id: 7, items: [orderItem({ name: 'Gift Card' })] }),
];
const rows = () => within(screen.getByRole('table', { name: 'Orders' })).getAllByRole('row').slice(1);

test('lists the orders without keys, each with a Details link', async () => {
	mockShop({ orders });
	renderRoute('/orders');

	await screen.findByRole('table', { name: 'Orders' });
	const [first, second] = rows();
	for (const text of ['Order fulfilled', 'Star Farm +2 more', '12', 'PayPal', '€11.98', '13/12/2026']) {
		expect(first).toHaveTextContent(text);
	}
	expect(second).toHaveTextContent('Gift Card');
	expect(second).not.toHaveTextContent('more');
	expect(within(first).getByRole('link', { name: 'Details of order 12' })).toHaveAttribute('href', '/orders/12');
	expect(document.body).not.toHaveTextContent('DEMO-');
});

test('searches by order ID and resets', async () => {
	mockShop({ orders });
	renderRoute('/orders');
	const search = await screen.findByRole('searchbox', { name: 'Search by order ID' });

	await userEvent.type(search, '#7');
	expect(rows()).toHaveLength(1);
	expect(rows()[0]).toHaveTextContent('Gift Card');

	await userEvent.type(search, '9');
	expect(screen.queryByRole('table')).not.toBeInTheDocument();
	expect(screen.getByText('No order matches that ID.')).toBeInTheDocument();

	await userEvent.click(screen.getByRole('button', { name: 'Reset filters' }));
	expect(search).toHaveValue('');
	expect(rows()).toHaveLength(2);
});

test('an empty list points to the store', async () => {
	mockShop();
	renderRoute('/orders');
	expect(await screen.findByText('You have no orders yet.')).toBeInTheDocument();
	expect(screen.getByRole('link', { name: 'Browse the store' })).toHaveAttribute('href', '/store');
});

test('a failed load offers a retry', async () => {
	mockShop({ ordersStatus: 500 });
	renderRoute('/orders');
	expect(await screen.findByRole('button', { name: 'Try again' })).toBeInTheDocument();
});
