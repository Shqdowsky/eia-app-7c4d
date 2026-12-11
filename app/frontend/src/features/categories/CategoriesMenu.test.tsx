import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, expect, test } from 'vitest';
import doc from '../../../../../docs/eneba-categories.md?raw';
import { toSearchParams } from '../../api/catalog';
import { mockApi } from '../../test/mockApi';
import { renderRoute } from '../../test/render';
import { parseStoreParams } from '../store';
import { categories, type Category } from './menu';

// jsdom has no modal dialogs.
beforeEach(() => {
	HTMLDialogElement.prototype.showModal = function () {
		this.open = true;
	};
	HTMLDialogElement.prototype.close = function () {
		this.open = false;
		this.dispatchEvent(new Event('close'));
	};
});

const flatten = (items: Category[], depth = 0): (Category & { depth: number })[] =>
	items.flatMap((item) => [{ ...item, depth }, ...flatten(item.items ?? [], depth + 1)]);

test('the menu has exactly the saved categories, in order', () => {
	const saved = [...doc.matchAll(/^( *)- (.+) \(`.*`\)\r?$/gm)].map((line) => `${line[1].length / 2} ${line[2]}`);
	expect(flatten(categories).map((item) => `${item.depth} ${item.name}`)).toEqual(saved);
});

test('the store page keeps every menu filter as written', () => {
	for (const { query } of flatten(categories)) {
		if (query === undefined) continue;
		const written = new URLSearchParams(query);
		const read = toSearchParams(parseStoreParams(written));
		expect([...read].sort()).toEqual([...written].sort());
	}
});

test('opens a submenu and applies its filter on the store page', async () => {
	mockApi();
	const { router } = renderRoute();
	const user = userEvent.setup();

	await user.click(screen.getByRole('button', { name: 'Categories' }));
	const menu = within(screen.getByRole('dialog', { name: 'Categories' }));
	expect(menu.getByRole('link', { name: 'All offers' })).toHaveAttribute('href', '/store');

	await user.click(menu.getByRole('button', { name: 'Games' }));
	expect(menu.getByRole('button', { name: 'Back' })).toHaveFocus();
	await user.click(menu.getByRole('button', { name: 'Platforms' }));
	await user.click(menu.getByRole('link', { name: 'Steam Games' }));

	expect(router.state.location.pathname).toBe('/store');
	expect(router.state.location.search).toBe('?product_type=Game&platform=Steam');
	expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
	await waitFor(() => expect(screen.getByRole('checkbox', { name: /Steam/ })).toBeChecked());
});

test('Back returns to the parent, and items without a filter are not links', async () => {
	mockApi();
	renderRoute();
	const user = userEvent.setup();

	await user.click(screen.getByRole('button', { name: 'Categories' }));
	await user.click(screen.getByRole('button', { name: 'eSIM' }));
	expect(screen.getByText('Airalo')).toHaveTextContent('Airalo (not available yet)');
	expect(screen.queryByRole('link', { name: /Airalo/ })).not.toBeInTheDocument();

	await user.click(screen.getByRole('button', { name: 'Back' }));
	expect(screen.getByRole('button', { name: 'eSIM' })).toHaveFocus();

	await user.click(screen.getByRole('button', { name: 'Close menu' }));
	expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
});
