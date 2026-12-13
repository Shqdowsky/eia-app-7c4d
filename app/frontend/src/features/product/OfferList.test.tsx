import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { expect, test, vi } from 'vitest';
import { offer } from '../../test/mockApi';
import OfferList from './OfferList';

const actions = { busy: false, onBuyNow: () => {}, onAddToCart: () => {} };

test('shows the seller, rating, price, stock, Buy now and add to cart per offer', async () => {
	const onBuyNow = vi.fn();
	const onAddToCart = vi.fn();
	render(
		<OfferList
			busy={false}
			onBuyNow={onBuyNow}
			onAddToCart={onAddToCart}
			offers={[
				offer(),
				offer({ id: 2, seller_name: 'PixelKeys', seller_rating: 4, price_cents: 699, stock_count: 1 }),
			]}
		/>,
	);

	const rows = screen.getAllByRole('listitem');
	expect(rows).toHaveLength(2);
	expect(rows[0]).toHaveTextContent('KeyVault');
	expect(rows[0]).toHaveTextContent('4.7 / 5');
	expect(rows[0]).toHaveTextContent('€5.99');
	expect(rows[0]).toHaveTextContent('12 in stock');
	expect(rows[1]).toHaveTextContent('PixelKeys');
	expect(rows[1]).toHaveTextContent('4.0 / 5');
	expect(rows[1]).toHaveTextContent('1 in stock');

	await userEvent.click(screen.getAllByRole('button', { name: 'Buy now' })[1]);
	expect(onBuyNow).toHaveBeenCalledWith(2);
	await userEvent.click(screen.getByRole('button', { name: 'Add to cart: PixelKeys' }));
	expect(onAddToCart).toHaveBeenCalledWith(2);
});

test('puts the two best-rated offers under "Recommended offers" and keeps the rest in API order under "Other offers"', () => {
	render(
		<OfferList
			{...actions}
			offers={[
				offer({ id: 1, seller_name: 'Cheapest', seller_rating: 3, price_cents: 599 }),
				offer({ id: 2, seller_name: 'TopRated', seller_rating: 5, price_cents: 999 }),
				offer({ id: 3, seller_name: 'SecondBest', seller_rating: 4.5, price_cents: 899 }),
				offer({ id: 4, seller_name: 'AlsoLowRated', seller_rating: 3, price_cents: 799 }),
			]}
		/>,
	);

	const recommended = screen.getByRole('heading', { name: 'Recommended offers' }).nextElementSibling;
	const recommendedRows = recommended ? Array.from(recommended.querySelectorAll('li')) : [];
	expect(recommendedRows).toHaveLength(2);
	expect(recommendedRows[0]).toHaveTextContent('TopRated');
	expect(recommendedRows[1]).toHaveTextContent('SecondBest');

	const other = screen.getByRole('heading', { name: 'Other offers' }).nextElementSibling;
	const otherRows = other ? Array.from(other.querySelectorAll('li')) : [];
	expect(otherRows).toHaveLength(2);
	expect(otherRows[0]).toHaveTextContent('Cheapest');
	expect(otherRows[1]).toHaveTextContent('AlsoLowRated');
});

test('omits the "Other offers" heading when two or fewer offers are returned', () => {
	render(<OfferList {...actions} offers={[offer({ id: 1 }), offer({ id: 2 })]} />);
	expect(screen.getByRole('heading', { name: 'Recommended offers' })).toBeInTheDocument();
	expect(screen.queryByRole('heading', { name: 'Other offers' })).not.toBeInTheDocument();
});

test('shows a message and no rows when there are no offers', () => {
	render(<OfferList {...actions} offers={[]} />);
	expect(screen.getByText('No sellers have this product in stock right now.')).toBeInTheDocument();
	expect(screen.queryByRole('listitem')).not.toBeInTheDocument();
});
