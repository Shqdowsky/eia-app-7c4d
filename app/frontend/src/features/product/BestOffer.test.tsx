import { render, screen } from '@testing-library/react';
import { expect, test } from 'vitest';
import { offer } from '../../test/mockApi';
import BestOffer from './BestOffer';

test('shows the lowest price across the offers with a disabled Buy now and Add to cart button', () => {
	render(
		<BestOffer
			offers={[
				offer({ id: 1, price_cents: 999 }),
				offer({ id: 2, price_cents: 599 }),
				offer({ id: 3, price_cents: 799 }),
			]}
		/>,
	);

	expect(screen.getByText('€5.99')).toBeInTheDocument();
	expect(screen.getByRole('button', { name: 'Buy now' })).toBeDisabled();
	expect(screen.getByRole('button', { name: 'Add to cart' })).toBeDisabled();

	const link = screen.getByRole('link', { name: '+2 offers from €7.99' });
	expect(link).toHaveAttribute('href', '#offers');
});

test('does not show the "offers from" link when it is the only offer', () => {
	render(<BestOffer offers={[offer({ id: 1, price_cents: 599 })]} />);
	expect(screen.queryByRole('link')).not.toBeInTheDocument();
});

test('renders nothing when there are no offers', () => {
	const { container } = render(<BestOffer offers={[]} />);
	expect(container).toBeEmptyDOMElement();
});
