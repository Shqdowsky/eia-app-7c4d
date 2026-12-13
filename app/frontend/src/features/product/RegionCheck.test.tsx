import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { expect, test, vi } from 'vitest';
import { filters, mockApi } from '../../test/mockApi';
import { renderWithStore } from '../../test/render';
import RegionCheck from './RegionCheck';

// RegionCheck only calls GET /api/filters, so a fixed response is enough here.
function mockFilters(countries: string[]) {
	const body = { ...filters, countries: countries.map((value) => ({ value, count: 1 })) };
	vi.stubGlobal(
		'fetch',
		async () => new Response(JSON.stringify(body), { status: 200, headers: { 'Content-Type': 'application/json' } }),
	);
}

test('for a Global region, always shows a tick and no country selector', async () => {
	mockApi();
	renderWithStore(<RegionCheck region="Global" />);
	expect(await screen.findByText('Works in every country')).toBeInTheDocument();
	expect(screen.queryByRole('combobox')).not.toBeInTheDocument();
});

test('defaults to Lithuania and shows a tick for a region it fits', async () => {
	mockFilters(['Lithuania', 'Brazil']);
	renderWithStore(<RegionCheck region="Europe" />);
	expect(await screen.findByRole('combobox', { name: 'Country' })).toHaveValue('Lithuania');
	expect(screen.getByText('Europe')).toBeInTheDocument();
	expect(screen.queryByText('✕')).not.toBeInTheDocument();
});

test('shows a cross once a country outside the product region is chosen', async () => {
	mockFilters(['Lithuania', 'Brazil']);
	renderWithStore(<RegionCheck region="Europe" />);
	const select = await screen.findByRole('combobox', { name: 'Country' });
	await userEvent.selectOptions(select, 'Brazil');
	expect(screen.getByText('✕')).toBeInTheDocument();
});

test('falls back to the first available country when Lithuania is not offered', async () => {
	mockFilters(['Austria', 'Brazil', 'Canada']);
	renderWithStore(<RegionCheck region="Europe" />);
	expect(await screen.findByRole('combobox', { name: 'Country' })).toHaveValue('Austria');
});
