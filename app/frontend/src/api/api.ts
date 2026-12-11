import { createApi, fetchBaseQuery } from '@reduxjs/toolkit/query/react';
import { toSearchParams, type FilterOptions, type ProductList, type StoreParams } from './catalog';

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
		getFilters: build.query<FilterOptions, void>({
			query: () => 'api/filters',
		}),
	}),
});

export const { useGetHealthQuery, useGetProductsQuery, useGetFiltersQuery } = api;
