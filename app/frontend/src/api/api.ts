import { createApi, fetchBaseQuery, type FetchBaseQueryError, type FetchBaseQueryMeta } from '@reduxjs/toolkit/query/react';
import type { SerializedError } from '@reduxjs/toolkit';
import type { Credentials, User } from './auth';
import type { Cart } from './cart';
import type { CheckoutRequest, Order } from './orders';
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
	tagTypes: ['Cart', 'Orders'],
	endpoints: (build) => ({
		// A 401 means signed out. The token is an httpOnly cookie the frontend never sees.
		getMe: build.query<User, void>({
			query: () => 'api/me',
		}),
		register: build.mutation<User, Credentials>({
			query: (body) => ({ url: 'api/auth/register', method: 'POST', body }),
			transformErrorResponse: withRetryAfter,
			onQueryStarted: (_, { dispatch, queryFulfilled }) =>
				whenFulfilled(queryFulfilled, (user) => {
					// Signing in merges the guest cart into the account's, so the cart is read again.
					// Cached orders may be another account's.
					dispatch(api.util.invalidateTags(['Cart', 'Orders']));
					dispatch(api.util.upsertQueryData('getMe', undefined, user));
				}),
		}),
		login: build.mutation<User, Credentials>({
			query: (body) => ({ url: 'api/auth/login', method: 'POST', body }),
			transformErrorResponse: withRetryAfter,
			onQueryStarted: (_, { dispatch, queryFulfilled }) =>
				whenFulfilled(queryFulfilled, (user) => {
					// Signing in merges the guest cart into the account's, so the cart is read again.
					// Cached orders may be another account's.
					dispatch(api.util.invalidateTags(['Cart', 'Orders']));
					dispatch(api.util.upsertQueryData('getMe', undefined, user));
				}),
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
		getCart: build.query<Cart, void>({
			query: () => 'api/cart',
			providesTags: ['Cart'],
		}),
		// Every cart write answers with the whole cart. After a failed one the cart is read again,
		// as stock or another tab may have changed it.
		addCartItem: build.mutation<Cart, number>({
			query: (offerId) => ({ url: 'api/cart/items', method: 'POST', body: { offer_id: offerId } }),
			invalidatesTags: (_, error) => (error ? ['Cart'] : []),
			onQueryStarted: (_, { dispatch, queryFulfilled }) =>
				whenFulfilled(queryFulfilled, (cart) => dispatch(api.util.upsertQueryData('getCart', undefined, cart))),
		}),
		setCartQuantity: build.mutation<Cart, { offerId: number; quantity: number }>({
			query: ({ offerId, quantity }) => ({ url: `api/cart/items/${offerId}`, method: 'PATCH', body: { quantity } }),
			invalidatesTags: (_, error) => (error ? ['Cart'] : []),
			onQueryStarted: (_, { dispatch, queryFulfilled }) =>
				whenFulfilled(queryFulfilled, (cart) => dispatch(api.util.upsertQueryData('getCart', undefined, cart))),
		}),
		removeCartItem: build.mutation<Cart, number>({
			query: (offerId) => ({ url: `api/cart/items/${offerId}`, method: 'DELETE' }),
			invalidatesTags: (_, error) => (error ? ['Cart'] : []),
			onQueryStarted: (_, { dispatch, queryFulfilled }) =>
				whenFulfilled(queryFulfilled, (cart) => dispatch(api.util.upsertQueryData('getCart', undefined, cart))),
		}),
		// After a failure too: a changed cart is the usual reason, and a lost answer may mean the order exists.
		checkout: build.mutation<Order, CheckoutRequest>({
			query: (body) => ({ url: 'api/checkout', method: 'POST', body }),
			invalidatesTags: ['Cart', 'Orders'],
		}),
		getOrders: build.query<{ items: Order[] }, void>({
			query: () => 'api/orders',
			providesTags: ['Orders'],
		}),
		getOrder: build.query<Order, string>({
			query: (id) => `api/orders/${encodeURIComponent(id)}`,
			providesTags: ['Orders'],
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

// Puts a mutation's answer into the cache.
async function whenFulfilled<T>(queryFulfilled: PromiseLike<{ data: T }>, store: (data: T) => void) {
	try {
		const { data } = await queryFulfilled;
		store(data);
	} catch {
		// The component shows the error.
	}
}

// Empty arguments are left out of the URL, so the API applies its own defaults.
function homeParams({ product_type, limit }: { product_type?: string; limit: number }) {
	const params: Record<string, string> = { limit: String(limit) };
	if (product_type) params.product_type = product_type;
	return params;
}

export const {
	useGetCartQuery,
	useAddCartItemMutation,
	useSetCartQuantityMutation,
	useRemoveCartItemMutation,
	useCheckoutMutation,
	useGetOrdersQuery,
	useGetOrderQuery,
	useGetHealthQuery,
	useGetMeQuery,
	useRegisterMutation,
	useLoginMutation,
	useLogoutMutation,
	useGetProductsQuery,
	useGetFiltersQuery,
	useGetProductQuery,
	useLazyGetProductQuery,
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
