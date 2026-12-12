import userEvent from '@testing-library/user-event';
import { screen } from '@testing-library/react';
import { expect, test } from 'vitest';
import { mockHome } from '../../test/mockApi';
import { renderWithRouter } from '../../test/render';
import GenreSquares from './GenreSquares';

test('shows one square per genre, linking to its filter, named by its value', async () => {
	mockHome({ genres: [{ value: 'RPG', count: 22 }, { value: 'Racing', count: 10 }] });
	renderWithRouter(<GenreSquares />);

	expect(await screen.findByRole('link', { name: /RPG/ })).toHaveAttribute('href', '/store?genre=RPG');
	expect(screen.getByRole('link', { name: /Racing/ })).toHaveAttribute('href', '/store?genre=Racing');
});

test('an unknown genre value falls back to the generic icon', async () => {
	mockHome({ genres: [{ value: 'Not A Real Genre', count: 1 }] });
	renderWithRouter(<GenreSquares />);

	const link = await screen.findByRole('link', { name: /Not A Real Genre/ });
	expect(link.querySelector('svg')).toBeInTheDocument();
});

test('shows 7 genres with their counts, and the rest after "Load more"', async () => {
	mockHome({ genres: Array.from({ length: 10 }, (_, index) => ({ value: `Genre ${index + 1}`, count: 100 + index })) });
	renderWithRouter(<GenreSquares />);

	expect(await screen.findByText('Genre 7')).toBeInTheDocument();
	expect(screen.getByText('106')).toBeInTheDocument();
	expect(screen.queryByText('Genre 8')).not.toBeInTheDocument();

	await userEvent.click(screen.getByRole('button', { name: 'Load more' }));

	expect(screen.getByText('Genre 10')).toBeInTheDocument();
});
