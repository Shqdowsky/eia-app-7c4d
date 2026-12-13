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
