import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { expect, test } from 'vitest';
import { mockSearch, suggestion } from '../../test/mockApi';
import { renderRoute } from '../../test/render';

const suggestCalls = (requests: URL[]) => requests.filter((url) => url.pathname === '/api/search/suggest');

test('submitting goes to /store with the trimmed text', async () => {
	mockSearch();
	const { router } = renderRoute('/');
	await userEvent.type(screen.getByRole('combobox', { name: 'Search games and products' }), '  witcher  {Enter}');
	expect(router.state.location.pathname).toBe('/store');
	expect(router.state.location.search).toBe('?q=witcher');
});

test('blank text does nothing', async () => {
	mockSearch();
	const { router } = renderRoute('/');
	await userEvent.type(screen.getByRole('combobox'), '   {Enter}');
	expect(router.state.location.pathname).toBe('/');
});

test('the field keeps the q of the Store page', async () => {
	mockSearch();
	renderRoute('/store?q=zelda');
	expect(screen.getByRole('combobox', { name: 'Search games and products' })).toHaveValue('zelda');
});

test('is hidden on checkout paths', () => {
	mockSearch();
	renderRoute('/checkout/pay');
	expect(screen.queryByRole('combobox')).not.toBeInTheDocument();
});

test('the mobile field opens with the icon and closes with the button or Escape', async () => {
	mockSearch();
	renderRoute('/');
	expect(screen.queryByRole('button', { name: 'Close search' })).not.toBeInTheDocument();

	await userEvent.click(screen.getByRole('button', { name: 'Open search' }));
	expect(screen.getByRole('combobox')).toHaveFocus();
	await userEvent.click(screen.getByRole('button', { name: 'Close search' }));
	expect(screen.queryByRole('button', { name: 'Close search' })).not.toBeInTheDocument();

	await userEvent.click(screen.getByRole('button', { name: 'Open search' }));
	await userEvent.keyboard('{Escape}');
	expect(screen.queryByRole('button', { name: 'Close search' })).not.toBeInTheDocument();
});

test('suggestions wait for the pause and for two characters', async () => {
	const requests = mockSearch();
	renderRoute('/');
	const input = screen.getByRole('combobox');

	await userEvent.type(input, 'w');
	await new Promise((resolve) => setTimeout(resolve, 350));
	expect(suggestCalls(requests)).toHaveLength(0);

	await userEvent.type(input, 'it');
	expect(suggestCalls(requests)).toHaveLength(0);
	await screen.findByRole('option', { name: /The Witcher 3/ });
	expect(suggestCalls(requests)).toHaveLength(1);
	expect(suggestCalls(requests)[0].searchParams.get('q')).toBe('wit');
});

test('a suggestion row shows name, platform and price', async () => {
	mockSearch([suggestion({ platform: '' }), suggestion({ id: 2, slug: 'b', name: 'Other', platform: 'Xbox' })]);
	renderRoute('/');
	await userEvent.type(screen.getByRole('combobox'), 'wi');
	const rows = await screen.findAllByRole('option');
	expect(rows[0]).toHaveTextContent('The Witcher 3');
	expect(rows[0]).toHaveTextContent('From€5.99');
	expect(rows[1]).toHaveTextContent('OtherXbox');
	expect(rows[0]).not.toHaveTextContent('Steam');
});

test('arrows move the highlight, Enter opens it, Escape closes the list', async () => {
	mockSearch([suggestion(), suggestion({ id: 2, slug: 'second', name: 'Second' })]);
	const { router } = renderRoute('/');
	const input = screen.getByRole('combobox');
	await userEvent.type(input, 'wi');
	await screen.findAllByRole('option');

	await userEvent.keyboard('{ArrowDown}{ArrowDown}');
	expect(screen.getByRole('option', { name: /Second/ })).toHaveAttribute('aria-selected', 'true');
	expect(input.getAttribute('aria-activedescendant')).toBe(screen.getByRole('option', { name: /Second/ }).id);
	await userEvent.keyboard('{ArrowUp}');
	expect(screen.getByRole('option', { name: /The Witcher 3/ })).toHaveAttribute('aria-selected', 'true');

	await userEvent.keyboard('{Escape}');
	expect(screen.queryByRole('listbox')).not.toBeInTheDocument();

	await userEvent.type(input, 't');
	await screen.findAllByRole('option');
	await userEvent.keyboard('{ArrowDown}{ArrowDown}{Enter}');
	expect(router.state.location.pathname).toBe('/products/second');
});

test('Enter without a highlight opens the results page', async () => {
	mockSearch();
	const { router } = renderRoute('/');
	await userEvent.type(screen.getByRole('combobox'), 'wi');
	await screen.findByRole('option');
	await userEvent.keyboard('{Enter}');
	expect(router.state.location.pathname).toBe('/store');
});

test('clicking a suggestion opens its product page', async () => {
	mockSearch();
	const { router } = renderRoute('/');
	await userEvent.type(screen.getByRole('combobox'), 'wi');
	await userEvent.click(await screen.findByRole('option', { name: /The Witcher 3/ }));
	await waitFor(() => expect(router.state.location.pathname).toBe('/products/the-witcher-3'));
});

test('says so when nothing matches', async () => {
	mockSearch([]);
	renderRoute('/');
	await userEvent.type(screen.getByRole('combobox'), 'zzz');
	expect(await screen.findByText('No suggestions')).toBeInTheDocument();
});

test('an empty focused field lists recent searches, which can be picked and removed', async () => {
	mockSearch();
	const { router } = renderRoute('/');
	const input = screen.getByRole('combobox');
	await userEvent.type(input, 'zelda{Enter}');
	await userEvent.clear(input);
	await userEvent.type(input, 'mario{Enter}');
	await userEvent.clear(input);

	const rows = within(await screen.findByRole('listbox', { name: 'Recent searches' })).getAllByRole('option');
	expect(rows.map((row) => row.textContent)).toEqual(['mario', 'zelda']);
	await userEvent.click(screen.getByRole('button', { name: 'Remove mario from recent searches' }));
	expect(screen.queryByRole('option', { name: /mario/ })).not.toBeInTheDocument();

	await userEvent.click(screen.getByRole('option', { name: /zelda/ }));
	expect(router.state.location.search).toBe('?q=zelda');
});

test('the clear button empties the field and keeps focus in it', async () => {
	mockSearch();
	renderRoute('/');
	const input = screen.getByRole('combobox');
	await userEvent.type(input, 'abc');
	await userEvent.click(screen.getByRole('button', { name: 'Clear search' }));
	expect(input).toHaveValue('');
	expect(input).toHaveFocus();
});
