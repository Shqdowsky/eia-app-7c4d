import { render, screen } from '@testing-library/react';
import { MemoryRouter } from 'react-router';
import { expect, test } from 'vitest';
import { product } from '../../../test/mockApi';
import ProductCard from './ProductCard';

function renderCard(overrides = {}) {
	return render(
		<MemoryRouter>
			<ProductCard product={product(overrides)} />
		</MemoryRouter>,
	);
}

test('is one link to the product page, named after the product', () => {
	renderCard();
	const links = screen.getAllByRole('link');
	expect(links).toHaveLength(1);
	expect(links[0]).toHaveAttribute('href', '/products/star-farm');
	expect(links[0]).toHaveAccessibleName('Star Farm');
});

test('shows the name, badges, price, offer count and cover placeholder', () => {
	renderCard();
	expect(screen.getByRole('heading', { name: 'Star Farm' })).toBeInTheDocument();
	for (const text of ['Steam', 'Global', 'RPG', '€5.99', '4 offers', 'SF']) {
		expect(screen.getByText(text)).toBeInTheDocument();
	}
});

test('renders no empty badge', () => {
	const { container } = renderCard({ platform: '', genre: '', offers_count: 1 });
	const empty = [...container.querySelectorAll('p')].filter((element) => !element.textContent);
	expect(empty).toHaveLength(0);
	expect(screen.getByText('1 offer')).toBeInTheDocument();
});
