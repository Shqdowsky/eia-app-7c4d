import { api } from '../../../api/base';

export type PaymentMethod = 'card' | 'paypal' | 'bank';

export const METHOD_NAMES: Record<PaymentMethod, string> = {
	card: 'Credit or debit card',
	paypal: 'PayPal',
	bank: 'Bank transfer',
};

export interface OrderItem {
	product_slug: string;
	name: string;
	platform: string;
	region: string;
	cover_url: string | null;
	seller_name: string;
	price_cents: number;
	quantity: number;
	keys: string[];
}

export interface Order {
	id: number;
	created_at: string;
	method: PaymentMethod;
	total_cents: number;
	currency: string;
	items: OrderItem[];
}

export interface CheckoutRequest {
	method: PaymentMethod;
	// Required for card, not sent otherwise. Payment is simulated; no card data exists.
	test_card?: 'success' | 'declined';
	expected_total_cents: number;
}

export const ordersApi = api.injectEndpoints({
	endpoints: (build) => ({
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
	}),
});

export const {
	useCheckoutMutation,
	useGetOrdersQuery,
	useGetOrderQuery,
} = ordersApi;
