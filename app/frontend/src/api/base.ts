import { createApi, fetchBaseQuery, type FetchBaseQueryError } from '@reduxjs/toolkit/query/react';
import type { SerializedError } from '@reduxjs/toolkit';

// The one cache and middleware. Each feature file adds its endpoints with api.injectEndpoints.
export const api = createApi({
	reducerPath: 'api',
	baseQuery: fetchBaseQuery({ baseUrl: '/' }),
	tagTypes: ['Cart', 'Orders'],
	endpoints: () => ({}),
});

// Puts a mutation's answer into the cache.
export async function whenFulfilled<T>(queryFulfilled: PromiseLike<{ data: T }>, store: (data: T) => void) {
	try {
		const { data } = await queryFulfilled;
		store(data);
	} catch {
		// The component shows the error.
	}
}

export function isNotFound(error: FetchBaseQueryError | SerializedError | undefined) {
	return !!error && 'status' in error && error.status === 404;
}
