import { api } from '../../api/base';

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

export const catalogApi = api.injectEndpoints({
	endpoints: (build) => ({
		getFilters: build.query<FilterOptions, string | void>({
			query: (q) => (q ? `api/filters?${new URLSearchParams({ q })}` : 'api/filters'),
		}),
		getProduct: build.query<ProductDetail, string>({
			query: (slug) => `api/products/${encodeURIComponent(slug)}`,
		}),
	}),
});

export const { useGetFiltersQuery, useGetProductQuery, useLazyGetProductQuery } = catalogApi;
