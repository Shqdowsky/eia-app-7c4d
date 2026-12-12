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

export interface ProductSummary {
	id: number;
	slug: string;
	name: string;
	platform: string;
	region: string;
	genre: string;
	cover_url: string | null;
	release_date: string;
	price_from_cents: number;
	currency: string;
	offers_count: number;
}

export interface ProductList {
	items: ProductSummary[];
	page: number;
	page_size: number;
	total: number;
}

export interface ProductOffer {
	id: number;
	seller_name: string;
	seller_rating: number;
	price_cents: number;
	currency: string;
	stock_count: number;
}

export interface ProductDetail {
	id: number;
	slug: string;
	name: string;
	description: string;
	platform: string;
	region: string;
	genre: string;
	product_type: string;
	operating_systems: string[];
	cover_url: string | null;
	release_date: string;
	price_from_cents: number | null;
	currency: string;
	offers: ProductOffer[];
}

export interface FilterValue {
	value: string;
	count: number;
}

export interface FilterOptions {
	platforms: FilterValue[];
	regions: FilterValue[];
	genres: FilterValue[];
	countries: FilterValue[];
	product_types: FilterValue[];
	operating_systems: FilterValue[];
	price: { min_cents: number; max_cents: number; currency: string };
}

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

export interface SearchSuggestion {
	id: number;
	slug: string;
	name: string;
	platform: string;
	price_from_cents: number;
	currency: string;
}

export interface SearchSuggestions {
	items: SearchSuggestion[];
}

export interface HomeBanner {
	id: number;
	title: string;
	image_url: string;
	thumb_url: string;
	link_url: string;
}

export interface HomeCategory {
	label: string;
	kind: 'type' | 'platform';
	value: string;
	icon: string;
}

export interface HomeProducts {
	items: ProductSummary[];
}

export interface HomeGenres {
	items: FilterValue[];
}
