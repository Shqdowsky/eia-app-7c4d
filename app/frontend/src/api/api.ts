import { createApi, fetchBaseQuery, type FetchBaseQueryError, type FetchBaseQueryMeta } from '@reduxjs/toolkit/query/react';
import type { SerializedError } from '@reduxjs/toolkit';
import type { Credentials, User } from './auth';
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
		// A 401 means signed out. The token is an httpOnly cookie the frontend never sees.
		getMe: build.query<User, void>({
			query: () => 'api/me',
		}),
		register: build.mutation<User, Credentials>({
			query: (body) => ({ url: 'api/auth/register', method: 'POST', body }),
			transformErrorResponse: withRetryAfter,
			onQueryStarted: (_, { dispatch, queryFulfilled }) =>
				storeUser(queryFulfilled, (user) => dispatch(api.util.upsertQueryData('getMe', undefined, user))),
		}),
		login: build.mutation<User, Credentials>({
			query: (body) => ({ url: 'api/auth/login', method: 'POST', body }),
			transformErrorResponse: withRetryAfter,
			onQueryStarted: (_, { dispatch, queryFulfilled }) =>
				storeUser(queryFulfilled, (user) => dispatch(api.util.upsertQueryData('getMe', undefined, user))),
		}),
		logout: build.mutation<void, void>({
			query: () => ({ url: 'api/auth/logout', method: 'POST' }),
			// RTK Query keeps old data when a refetch fails, so the whole cache is dropped.
			async onQueryStarted(_, { dispatch, queryFulfilled }) {
				try {
					await queryFulfilled;
					dispatch(api.util.resetApiState());
				} catch {
					// The component shows the error.
				}
			},
		}),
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

// Errors carry no headers, so the wait of a 429 is copied onto the error. 60 s is the API's limit window.
function withRetryAfter(error: FetchBaseQueryError, meta?: FetchBaseQueryMeta) {
	return { ...error, retryAfter: Number(meta?.response?.headers.get('Retry-After')) || 60 };
}

// Puts the user from register or login into getMe's cache.
async function storeUser(queryFulfilled: PromiseLike<{ data: User }>, store: (user: User) => void) {
	try {
		const { data } = await queryFulfilled;
		store(data);
	} catch {
		// The form shows the error.
	}
}

// Empty arguments are left out of the URL, so the API applies its own defaults.
function homeParams({ product_type, limit }: { product_type?: string; limit: number }) {
	const params: Record<string, string> = { limit: String(limit) };
	if (product_type) params.product_type = product_type;
	return params;
}

export const {
	useGetHealthQuery,
	useGetMeQuery,
	useRegisterMutation,
	useLoginMutation,
	useLogoutMutation,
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
