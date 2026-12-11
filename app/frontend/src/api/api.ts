import { createApi, fetchBaseQuery, type FetchBaseQueryError } from '@reduxjs/toolkit/query/react';
import type { SerializedError } from '@reduxjs/toolkit';
import {
	toSearchParams,
	type FilterOptions,
	type ProductDetail,
	type ProductList,
	type SearchSuggestions,
	type StoreParams,
} from './catalog';

export interface Health {
	status: 'ok' | 'error';
	db: 'ok' | 'error';
}

export const api = createApi({
	reducerPath: 'api',
	baseQuery: fetchBaseQuery({ baseUrl: '/' }),
	endpoints: (build) => ({
		getHealth: build.query<Health, void>({
			query: () => 'healthz',
		}),
		getProducts: build.query<ProductList, StoreParams>({
			query: (params) => {
				const search = toSearchParams(params).toString();
				return search ? `api/products?${search}` : 'api/products';
			},
		}),
		getFilters: build.query<FilterOptions, string | void>({
			query: (q) => (q ? `api/filters?${new URLSearchParams({ q })}` : 'api/filters'),
		}),
		searchSuggest: build.query<SearchSuggestions, string>({
			query: (q) => `api/search/suggest?${new URLSearchParams({ q })}`,
		}),
		getProduct: build.query<ProductDetail, string>({
			query: (slug) => `api/products/${encodeURIComponent(slug)}`,
		}),
	}),
});

export const {
	useGetHealthQuery,
	useGetProductsQuery,
	useGetFiltersQuery,
	useGetProductQuery,
	useSearchSuggestQuery,
} = api;

export function isNotFound(error: FetchBaseQueryError | SerializedError | undefined) {
	return !!error && 'status' in error && error.status === 404;
}
