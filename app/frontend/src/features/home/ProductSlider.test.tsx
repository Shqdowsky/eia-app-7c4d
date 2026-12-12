import { fireEvent, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router';
import { expect, test, vi } from 'vitest';
import { product } from '../../test/mockApi';
import ProductSlider from './ProductSlider';

function renderSlider(count: number) {
	const items = Array.from({ length: count }, (_, index) => product({ id: index + 1, slug: `p-${index + 1}`, name: `Product ${index + 1}` }));
	const query = { data: { items }, isError: false, refetch: () => {} };
	return render(
		<MemoryRouter>
			<ProductSlider heading="Top games" query={query} to="/store?product_type=Game" />
		</MemoryRouter>,
	);
}

const previous = () => screen.queryByRole('button', { name: 'Previous: Top games' });
const next = () => screen.queryByRole('button', { name: 'Next: Top games' });

test('every item is in one scrolling row, with a "Show all" link', () => {
	renderSlider(15);
	expect(screen.getAllByRole('listitem')).toHaveLength(15);
	expect(screen.getByRole('link', { name: 'Show all: Top games' })).toHaveAttribute('href', '/store?product_type=Game');
});

test('arrows scroll by one row width and disable at the ends', async () => {
	renderSlider(15);
	const list = screen.getByRole('list');
	const scrollBy = vi.fn();
	Object.defineProperties(list, { clientWidth: { value: 1200 }, scrollWidth: { value: 3280 }, scrollBy: { value: scrollBy } });
	expect(previous()).toBeDisabled();

	await userEvent.click(next()!);
	expect(scrollBy).toHaveBeenCalledWith({ left: 1200, behavior: 'smooth' });

	fireEvent.scroll(list, { target: { scrollLeft: 2080 } });
	expect(next()).toBeDisabled();
	expect(previous()).toBeEnabled();
});

test('5 or fewer items have no arrows', () => {
	renderSlider(5);
	expect(previous()).not.toBeInTheDocument();
	expect(next()).not.toBeInTheDocument();
});
