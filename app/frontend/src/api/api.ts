import { createApi, fetchBaseQuery, type FetchBaseQueryError } from '@reduxjs/toolkit/query/react';
import type { SerializedError } from '@reduxjs/toolkit';
import {
	toSearchParams,
	type FilterOptions,
	type HomeBanner,
	type HomeCategory,
	type HomeGenres,
	type HomeProducts,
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
		getHomeBanners: build.query<{ items: HomeBanner[] }, void>({
			query: () => 'api/home/banners',
		}),
		getHomeCategories: build.query<{ items: HomeCategory[] }, void>({
			query: () => 'api/home/categories',
		}),
		getHomeGenres: build.query<HomeGenres, void>({
			query: () => 'api/home/genres',
		}),
		getBestSellers: build.query<HomeProducts, { product_type?: string; limit: number }>({
			query: (params) => `api/home/best-sellers?${new URLSearchParams(homeParams(params))}`,
		}),
		getPopular: build.query<HomeProducts, { product_type?: string; limit: number }>({
			query: (params) => `api/home/popular?${new URLSearchParams(homeParams(params))}`,
		}),
	}),
});

// Empty arguments are left out of the URL, so the API applies its own defaults.
function homeParams({ product_type, limit }: { product_type?: string; limit: number }) {
	const params: Record<string, string> = { limit: String(limit) };
	if (product_type) params.product_type = product_type;
	return params;
}

export const {
	useGetHealthQuery,
	useGetProductsQuery,
	useGetFiltersQuery,
	useGetProductQuery,
	useSearchSuggestQuery,
	useGetHomeBannersQuery,
	useGetHomeCategoriesQuery,
	useGetHomeGenresQuery,
	useGetBestSellersQuery,
	useGetPopularQuery,
} = api;

export function isNotFound(error: FetchBaseQueryError | SerializedError | undefined) {
	return !!error && 'status' in error && error.status === 404;
}
