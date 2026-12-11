import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { expect, test } from 'vitest';
import { mockApi } from '../../../test/mockApi';
import { renderRoute } from '../../../test/render';

async function renderSidebar(url = '/store') {
	const requests = mockApi();
	const view = renderRoute(url);
	await screen.findByRole('group', { name: /Platforms/ });
	return { ...view, requests, search: () => view.router.state.location.search };
}

test('checking and unchecking a value updates the URL and the request', async () => {
	const { search, requests } = await renderSidebar('/store?page=2');
	const steam = screen.getByRole('checkbox', { name: /Steam/ });

	await userEvent.click(steam);
	expect(search()).toBe('?platform=Steam');
	expect(steam).toBeChecked();
	await waitFor(() => expect(requests.at(-1)?.search).toBe('?platform=Steam'));

	await userEvent.click(steam);
	expect(search()).toBe('');
});

test('hides a group with no values', async () => {
	await renderSidebar();
	expect(screen.queryByRole('group', { name: 'Operating system' })).not.toBeInTheDocument();
});

test('a long group shows 8 values, keeps checked ones and opens the rest', async () => {
	await renderSidebar('/store?genre=Genre+10');
	const group = screen.getByRole('group', { name: /Genres/ });
	expect(within(group).getAllByRole('checkbox')).toHaveLength(9);

	await userEvent.click(within(group).getByRole('button', { name: /1 more/ }));
	expect(within(group).getAllByRole('checkbox')).toHaveLength(10);

	await userEvent.click(within(group).getByRole('button', { name: /Show less/ }));
	expect(within(group).getAllByRole('checkbox')).toHaveLength(9);
});

test.each([/Price range/, /Country/, /Platforms/])('the arrow hides and opens the %s filter', async (name) => {
	await renderSidebar();
	const arrow = screen.getByRole('button', { name });
	const content = document.getElementById(arrow.getAttribute('aria-controls')!);
	expect(content).toBeVisible();

	await userEvent.click(arrow);
	expect(arrow).toHaveAttribute('aria-expanded', 'false');
	expect(content).not.toBeVisible();

	await userEvent.click(arrow);
	expect(content).toBeVisible();
});

test('a group header counts its checked values', async () => {
	await renderSidebar('/store?platform=Steam&platform=Xbox');
	expect(screen.getByRole('button', { name: /Platforms/ })).toHaveTextContent('2 selected');
});

test('the country dropdown picks one country and "All countries" clears it', async () => {
	const { search } = await renderSidebar();
	const select = screen.getByRole('combobox', { name: 'Country' });

	await userEvent.selectOptions(select, 'Brazil');
	expect(search()).toBe('?country=Brazil');
	expect(select).toHaveValue('Brazil');

	await userEvent.selectOptions(select, 'All countries');
	expect(search()).toBe('');
});

test('the country dropdown says how many countries a shared link carries', async () => {
	await renderSidebar('/store?country=Austria&country=Brazil');
	expect(screen.getByRole('option', { name: '2 countries' })).toHaveProperty('selected', true);
});

test('price inputs apply in cents on Enter or blur, not while typing', async () => {
	const { search } = await renderSidebar();
	const from = screen.getByRole('textbox', { name: 'From' });

	await userEvent.type(from, '10,5');
	expect(search()).toBe('');
	await userEvent.keyboard('{Enter}');
	expect(search()).toBe('?price_min=1050');
	expect(from).toHaveFocus();

	await userEvent.type(screen.getByRole('textbox', { name: 'To' }), '30');
	await userEvent.tab();
	expect(search()).toBe('?price_min=1050&price_max=3000');
});

test('a price that is not a number is undone', async () => {
	const { search } = await renderSidebar('/store?price_min=500');
	const from = screen.getByRole('textbox', { name: 'From' });
	await userEvent.type(from, 'abc{Enter}');
	expect(from).toHaveValue('5');
	expect(search()).toBe('?price_min=500');
});

test('Clear all removes every filter, keeps the sort and empties the inputs', async () => {
	const { search } = await renderSidebar('/store?genre=RPG&price_max=900&sort=newest');
	const sidebar = within(screen.getByRole('complementary', { name: 'Filters' }));
	await userEvent.click(sidebar.getByRole('button', { name: 'Clear all' }));
	expect(search()).toBe('?sort=newest');
	expect(screen.getByRole('textbox', { name: 'To' })).toHaveValue('');
	expect(sidebar.queryByRole('button', { name: 'Clear all' })).not.toBeInTheDocument();
});

test('the Filters button counts active filters and opens the panel', async () => {
	await renderSidebar('/store?genre=RPG&genre=Racing&price_max=900');
	const button = screen.getByRole('button', { name: 'Filters (3)' });
	const panel = document.getElementById(button.getAttribute('aria-controls')!);

	expect(button).toHaveAttribute('aria-expanded', 'false');
	expect(panel).toHaveClass('hidden');
	await userEvent.click(button);
	expect(button).toHaveAttribute('aria-expanded', 'true');
	expect(panel).not.toHaveClass('hidden');
});
