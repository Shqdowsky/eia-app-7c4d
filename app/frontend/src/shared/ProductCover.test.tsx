import { render, screen } from '@testing-library/react';
import { expect, test } from 'vitest';
import ProductCover from './ProductCover';

test('draws initials when there is no cover, and the cover when there is one', () => {
	const { container, rerender } = render(<ProductCover name="Star Farm" coverUrl={null} />);
	expect(screen.getByText('SF')).toBeInTheDocument();
	expect(container.querySelector('img')).toBeNull();

	rerender(<ProductCover name="Star Farm" coverUrl="/cover.png" />);
	expect(container.querySelector('img')).toHaveAttribute('src', '/cover.png');
	expect(screen.queryByText('SF')).not.toBeInTheDocument();
});

test('takes one initial per word, also with accents and apostrophes', () => {
	render(<ProductCover name="Pokémon: Assassin's Arceus" coverUrl={null} />);
	expect(screen.getByText('PAA')).toBeInTheDocument();
});

test('the placeholder is decorative, the cover image has no alt text', () => {
	render(<ProductCover name="Star Farm" coverUrl={null} />);
	expect(screen.getByText('SF')).toHaveAttribute('aria-hidden', 'true');

	const { container } = render(<ProductCover name="Star Farm" coverUrl="/cover.png" />);
	expect(container.querySelector('img')).toHaveAttribute('alt', '');
});
