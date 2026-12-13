import { api } from '../../../api/base';
import type { FilterValue, ProductSummary } from '../../../shared';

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

// Empty arguments are left out of the URL, so the API applies its own defaults.
function homeParams({ product_type, limit }: { product_type?: string; limit: number }) {
	const params: Record<string, string> = { limit: String(limit) };
	if (product_type) params.product_type = product_type;
	return params;
}

export const homeApi = api.injectEndpoints({
	endpoints: (build) => ({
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

export const {
	useGetHomeBannersQuery,
	useGetHomeCategoriesQuery,
	useGetHomeGenresQuery,
	useGetBestSellersQuery,
	useGetPopularQuery,
} = homeApi;
