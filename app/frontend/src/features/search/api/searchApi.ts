import { api } from '../../../api/base';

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

export const searchApi = api.injectEndpoints({
	endpoints: (build) => ({
		searchSuggest: build.query<SearchSuggestions, string>({
			query: (q) => `api/search/suggest?${new URLSearchParams({ q })}`,
		}),
	}),
});

export const { useSearchSuggestQuery } = searchApi;
