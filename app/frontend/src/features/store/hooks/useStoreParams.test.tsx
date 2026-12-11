import { act, renderHook } from '@testing-library/react';
import type { ReactNode } from 'react';
import { MemoryRouter, useLocation } from 'react-router';
import { expect, test } from 'vitest';
import { useStoreParams } from './useStoreParams';

function renderParams(url: string) {
	return renderHook(() => ({ ...useStoreParams(), search: useLocation().search }), {
		wrapper: ({ children }: { children: ReactNode }) => <MemoryRouter initialEntries={[url]}>{children}</MemoryRouter>,
	});
}

test('reads every value from the URL', () => {
	const { result } = renderParams(
		'/store?platform=Steam&platform=Xbox&os=Mac&price_min=100&price_max=900&sort=newest&page=3',
	);
	expect(result.current.params).toMatchObject({
		platform: ['Steam', 'Xbox'],
		os: ['Mac'],
		genre: [],
		price_min: 100,
		price_max: 900,
		sort: 'newest',
		page: 3,
	});
	expect(result.current.activeFilters).toBe(5);
});

test.each(['sort=cheap', 'page=abc', 'page=0', 'price_min=-5', 'price_max=1.5', 'genre='])(
	'falls back to the default for %s',
	(query) => {
		const { result } = renderParams(`/store?${query}`);
		expect(result.current.params).toMatchObject({
			genre: [],
			price_min: undefined,
			price_max: undefined,
			sort: 'popularity',
			page: 1,
		});
	},
);

test('reads a reversed price range the other way round', () => {
	const { result } = renderParams('/store?price_min=900&price_max=100');
	expect(result.current.params).toMatchObject({ price_min: 100, price_max: 900 });
});

test('a filter or sort change resets the page and omits defaults', () => {
	const { result } = renderParams('/store?page=4&sort=newest');
	act(() => result.current.update({ genre: ['RPG'] }));
	expect(result.current.search).toBe('?genre=RPG&sort=newest');
	act(() => result.current.update({ sort: 'popularity' }));
	expect(result.current.search).toBe('?genre=RPG');
	act(() => result.current.update({ page: 2 }));
	expect(result.current.search).toBe('?genre=RPG&page=2');
	act(() => result.current.clearFilters());
	expect(result.current.search).toBe('');
});

test('reads the search text, and relevance becomes the default sort', () => {
	const { result } = renderParams('/store?q=%20witcher%20');
	expect(result.current.params).toMatchObject({ q: 'witcher', sort: 'relevance' });
	expect(result.current.activeFilters).toBe(0);
});

test('with a search text, an explicit popularity sort stays in the URL', () => {
	const { result } = renderParams('/store?q=witcher');
	act(() => result.current.update({ sort: 'popularity' }));
	expect(result.current.search).toBe('?q=witcher&sort=popularity');
	act(() => result.current.update({ q: '' }));
	expect(result.current.search).toBe('');
});

test('clearing filters keeps the text, clearing all drops it', () => {
	const { result } = renderParams('/store?q=witcher&genre=RPG&sort=newest');
	act(() => result.current.clearFilters());
	expect(result.current.search).toBe('?q=witcher&sort=newest');
	act(() => result.current.clearAll());
	expect(result.current.search).toBe('');
});
