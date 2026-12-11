import { useSearchParams, type NavigateOptions } from 'react-router';
import { LIST_KEYS, SORTS, toSearchParams, type ListKey, type StoreParams } from '../../../api/catalog';

function wholeNumber(text: string | null) {
	const number = text && /^\d+$/.test(text) ? Number(text) : undefined;
	return Number.isSafeInteger(number) ? number : undefined;
}

export function parseStoreParams(search: URLSearchParams): StoreParams {
	const lists = Object.fromEntries(
		LIST_KEYS.map((key) => [key, search.getAll(key).filter((value) => value.trim())]),
	) as Record<ListKey, string[]>;

	let price_min = wholeNumber(search.get('price_min'));
	let price_max = wholeNumber(search.get('price_max'));
	// The API rejects a reversed range, so read it the other way round.
	if (price_min !== undefined && price_max !== undefined && price_min > price_max) {
		[price_min, price_max] = [price_max, price_min];
	}

	return {
		...lists,
		price_min,
		price_max,
		sort: SORTS.find((sort) => sort === search.get('sort')) ?? 'popularity',
		page: wholeNumber(search.get('page')) || 1,
	};
}

export function useStoreParams() {
	const [search, setSearch] = useSearchParams();
	const params = parseStoreParams(search);

	// Anything but a page change goes back to page 1.
	function update(patch: Partial<StoreParams>, options?: NavigateOptions) {
		// flushSync, or a clicked checkbox shows its old state until the router's transition ends.
		setSearch(toSearchParams({ ...params, page: 1, ...patch }), { flushSync: true, ...options });
	}

	function clearFilters() {
		const empty = Object.fromEntries(LIST_KEYS.map((key) => [key, []]));
		update({ ...empty, price_min: undefined, price_max: undefined });
	}

	const activeFilters =
		LIST_KEYS.reduce((sum, key) => sum + params[key].length, 0) +
		(params.price_min === undefined ? 0 : 1) +
		(params.price_max === undefined ? 0 : 1);

	return { params, update, clearFilters, activeFilters };
}
