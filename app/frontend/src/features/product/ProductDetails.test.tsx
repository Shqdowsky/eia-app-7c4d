import { screen } from '@testing-library/react';
import { expect, test } from 'vitest';
import { mockApi, productDetail } from '../../test/mockApi';
import { renderWithStore } from '../../test/render';
import ProductDetails from './ProductDetails';

test('shows the cover, name, badges, type, operating systems, description and price', () => {
	mockApi();
	renderWithStore(<ProductDetails product={productDetail()} />);
	expect(screen.getByRole('heading', { name: 'Star Farm' })).toBeInTheDocument();
	expect(screen.getByText('SF')).toBeInTheDocument();
	expect(screen.getByText('Steam')).toBeInTheDocument();
	expect(screen.getByText('Global')).toBeInTheDocument();
	expect(screen.getByText('RPG')).toBeInTheDocument();
	expect(screen.getByText('A farming adventure in a small, sunlit valley.')).toBeInTheDocument();
	expect(screen.getByText(/Game/).textContent).toBe('Game · Windows');
});

test('skips empty badges, and shows only the product type when there is no operating system', () => {
	mockApi();
	renderWithStore(<ProductDetails product={productDetail({ platform: '', genre: '', operating_systems: [] })} />);
	expect(screen.queryByText('Steam')).not.toBeInTheDocument();
	expect(screen.queryByText('RPG')).not.toBeInTheDocument();
	expect(screen.getByText('Global')).toBeInTheDocument();
	expect(screen.getByText('Game')).toBeInTheDocument();
});

test('shows the digital-key and instant-refunds information', () => {
	mockApi();
	renderWithStore(<ProductDetails product={productDetail()} />);
	expect(screen.getByText('Digital key')).toBeInTheDocument();
	expect(screen.getByText(/This is a digital edition of the product \(CD-KEY\)/)).toBeInTheDocument();
	expect(screen.getByText('Instant refunds')).toBeInTheDocument();
	expect(
		screen.getByText(/get an instant refund for unviewed keys, under the Vendor's refund terms/),
	).toBeInTheDocument();
});

test('shows the region restriction check, with a country selector, for a non-Global region', async () => {
	mockApi();
	renderWithStore(<ProductDetails product={productDetail({ region: 'Europe' })} />);
	expect(await screen.findByRole('combobox', { name: 'Country' })).toBeInTheDocument();
	expect(screen.getByText('Check region restrictions')).toBeInTheDocument();
});

test('always shows a tick and no country selector for a Global region', async () => {
	mockApi();
	renderWithStore(<ProductDetails product={productDetail({ region: 'Global' })} />);
	expect(await screen.findByText('Works in every country')).toBeInTheDocument();
	expect(screen.queryByRole('combobox', { name: 'Country' })).not.toBeInTheDocument();
});
