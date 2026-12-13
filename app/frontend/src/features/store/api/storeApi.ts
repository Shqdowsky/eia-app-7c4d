import { api } from '../../../api/base';
import type { ProductList } from '../../../shared';

export const LIST_KEYS = ['platform', 'region', 'genre', 'country', 'product_type', 'os'] as const;
export const SORTS = ['popularity', 'newest', 'price_asc', 'price_desc'] as const;

export type ListKey = (typeof LIST_KEYS)[number];
export type Sort = (typeof SORTS)[number];
// relevance is only the API's default order for a text search; a client never sends it.
export type SortValue = Sort | 'relevance';

export type StoreParams = Record<ListKey, string[]> & {
	price_min?: number;
	price_max?: number;
	q: string;
	sort: SortValue;
	page: number;
};

// The page URL and the API request use the same names, so both are built here.
export function toSearchParams(params: StoreParams) {
	const search = new URLSearchParams();
	if (params.q) search.set('q', params.q);
	for (const key of LIST_KEYS) {
		for (const value of params[key]) search.append(key, value);
	}
	if (params.price_min !== undefined) search.set('price_min', String(params.price_min));
	if (params.price_max !== undefined) search.set('price_max', String(params.price_max));
	// With q the API's default is relevance, so popularity has to be sent explicitly.
	if (params.sort !== 'relevance' && (params.sort !== 'popularity' || params.q)) search.set('sort', params.sort);
	if (params.page > 1) search.set('page', String(params.page));
	return search;
}

export const storeApi = api.injectEndpoints({
	endpoints: (build) => ({
		getProducts: build.query<ProductList, StoreParams>({
			query: (params) => {
				const search = toSearchParams(params).toString();
				return search ? `api/products?${search}` : 'api/products';
			},
		}),
	}),
});

export const { useGetProductsQuery } = storeApi;
