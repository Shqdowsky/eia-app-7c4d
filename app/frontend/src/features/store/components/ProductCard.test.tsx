import { render, screen } from '@testing-library/react';
import { expect, test } from 'vitest';
import { product } from '../../../test/mockApi';
import ProductCard from './ProductCard';

test('shows the name, badges, price and offer count, with no link', () => {
	render(<ProductCard product={product()} />);
	expect(screen.getByRole('heading', { name: 'Star Farm' })).toBeInTheDocument();
	for (const text of ['Steam', 'Global', 'RPG', '€5.99', '4 offers']) {
		expect(screen.getByText(text)).toBeInTheDocument();
	}
	expect(screen.queryByRole('link')).not.toBeInTheDocument();
});

test('draws initials when there is no cover, and uses the cover when there is one', () => {
	const { container, rerender } = render(<ProductCard product={product()} />);
	expect(screen.getByText('SF')).toBeInTheDocument();
	expect(container.querySelector('img')).toBeNull();

	rerender(<ProductCard product={product({ cover_url: '/cover.png' })} />);
	expect(container.querySelector('img')).toHaveAttribute('src', '/cover.png');
	expect(screen.queryByText('SF')).not.toBeInTheDocument();
});

test('takes one initial per word, also with accents and apostrophes', () => {
	render(<ProductCard product={product({ name: "Pokémon: Assassin's Arceus" })} />);
	expect(screen.getByText('PAA')).toBeInTheDocument();
});

test('renders no empty badge', () => {
	const { container } = render(<ProductCard product={product({ platform: '', genre: '', offers_count: 1 })} />);
	const empty = [...container.querySelectorAll('p')].filter((element) => !element.textContent);
	expect(empty).toHaveLength(0);
	expect(screen.getByText('1 offer')).toBeInTheDocument();
});
