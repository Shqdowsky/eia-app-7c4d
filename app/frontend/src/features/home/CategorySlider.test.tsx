import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { expect, test, vi } from 'vitest';
import { category, mockHome } from '../../test/mockApi';
import { renderWithRouter } from '../../test/render';
import CategorySlider from './CategorySlider';

test('a type item links to its product_type filter and a platform item to its platform filter', async () => {
	mockHome({
		categories: [
			category({ label: 'Game', kind: 'type', value: 'Game', icon: 'game' }),
			category({ label: 'Steam', kind: 'platform', value: 'Steam', icon: 'steam' }),
		],
	});
	renderWithRouter(<CategorySlider />);

	expect(await screen.findByRole('link', { name: 'Game' })).toHaveAttribute('href', '/store?product_type=Game');
	expect(screen.getByRole('link', { name: 'Steam' })).toHaveAttribute('href', '/store?platform=Steam');
});

test('an unknown icon slug falls back to the generic icon', async () => {
	mockHome({ categories: [category({ label: 'Mystery', value: 'Mystery', icon: 'no-such-icon' })] });
	renderWithRouter(<CategorySlider />);

	const link = await screen.findByRole('link', { name: 'Mystery' });
	expect(link.querySelector('svg')).toBeInTheDocument();
});

test('the previous and next arrows scroll the row', async () => {
	Element.prototype.scrollBy = vi.fn();
	mockHome();
	renderWithRouter(<CategorySlider />);
	await screen.findByRole('link', { name: 'Game' });

	await userEvent.click(screen.getByRole('button', { name: 'Next categories' }));
	await userEvent.click(screen.getByRole('button', { name: 'Previous categories' }));

	expect(Element.prototype.scrollBy).toHaveBeenCalledTimes(2);
});
