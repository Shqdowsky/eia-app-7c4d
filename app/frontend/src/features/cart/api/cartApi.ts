import { api, whenFulfilled } from '../../../api/base';

export interface CartItem {
	offer_id: number;
	product_slug: string;
	name: string;
	platform: string;
	region: string;
	cover_url: string | null;
	seller_name: string;
	price_cents: number;
	currency: string;
	quantity: number;
	max_quantity: number;
	line_total_cents: number;
	// false: the offer is inactive or short of stock; the line is left out of count and total_cents.
	available: boolean;
}

export interface Cart {
	items: CartItem[];
	count: number;
	total_cents: number;
	currency: string;
}

export const cartApi = api.injectEndpoints({
	endpoints: (build) => ({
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
				whenFulfilled(queryFulfilled, (cart) => dispatch(cartApi.util.upsertQueryData('getCart', undefined, cart))),
		}),
		setCartQuantity: build.mutation<Cart, { offerId: number; quantity: number }>({
			query: ({ offerId, quantity }) => ({ url: `api/cart/items/${offerId}`, method: 'PATCH', body: { quantity } }),
			invalidatesTags: (_, error) => (error ? ['Cart'] : []),
			onQueryStarted: (_, { dispatch, queryFulfilled }) =>
				whenFulfilled(queryFulfilled, (cart) => dispatch(cartApi.util.upsertQueryData('getCart', undefined, cart))),
		}),
		removeCartItem: build.mutation<Cart, number>({
			query: (offerId) => ({ url: `api/cart/items/${offerId}`, method: 'DELETE' }),
			invalidatesTags: (_, error) => (error ? ['Cart'] : []),
			onQueryStarted: (_, { dispatch, queryFulfilled }) =>
				whenFulfilled(queryFulfilled, (cart) => dispatch(cartApi.util.upsertQueryData('getCart', undefined, cart))),
		}),
	}),
});

export const {
	useGetCartQuery,
	useAddCartItemMutation,
	useSetCartQuantityMutation,
	useRemoveCartItemMutation,
} = cartApi;
