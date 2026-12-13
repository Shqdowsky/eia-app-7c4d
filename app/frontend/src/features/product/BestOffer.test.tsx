import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { expect, test, vi } from 'vitest';
import { offer } from '../../test/mockApi';
import BestOffer from './BestOffer';

const actions = { busy: false, onBuyNow: () => {}, onAddToCart: () => {} };

test('shows the lowest price across the offers, and both buttons act on that offer', async () => {
	const onBuyNow = vi.fn();
	const onAddToCart = vi.fn();
	render(
		<BestOffer
			busy={false}
			onBuyNow={onBuyNow}
			onAddToCart={onAddToCart}
			offers={[
				offer({ id: 1, price_cents: 999 }),
				offer({ id: 2, price_cents: 599 }),
				offer({ id: 3, price_cents: 799 }),
			]}
		/>,
	);

	expect(screen.getByText('€5.99')).toBeInTheDocument();
	await userEvent.click(screen.getByRole('button', { name: 'Buy now' }));
	await userEvent.click(screen.getByRole('button', { name: 'Add to cart' }));
	expect(onBuyNow).toHaveBeenCalledWith(2);
	expect(onAddToCart).toHaveBeenCalledWith(2);

	const link = screen.getByRole('link', { name: '+2 offers from €7.99' });
	expect(link).toHaveAttribute('href', '#offers');
});

test('does not show the "offers from" link when it is the only offer', () => {
	render(<BestOffer {...actions} offers={[offer({ id: 1, price_cents: 599 })]} />);
	expect(screen.queryByRole('link')).not.toBeInTheDocument();
});

test('renders nothing when there are no offers', () => {
	const { container } = render(<BestOffer {...actions} offers={[]} />);
	expect(container).toBeEmptyDOMElement();
});
