import type { FetchBaseQueryError, FetchBaseQueryMeta } from '@reduxjs/toolkit/query/react';
import { api, whenFulfilled } from '../../../api/base';

export interface User {
	id: number;
	email: string;
}

export interface Credentials {
	email: string;
	password: string;
}

// Errors carry no headers, so the wait of a 429 is copied onto the error. 60 s is the API's limit window.
function withRetryAfter(error: FetchBaseQueryError, meta?: FetchBaseQueryMeta) {
	return { ...error, retryAfter: Number(meta?.response?.headers.get('Retry-After')) || 60 };
}

export const authApi = api.injectEndpoints({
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
					dispatch(authApi.util.upsertQueryData('getMe', undefined, user));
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
					dispatch(authApi.util.upsertQueryData('getMe', undefined, user));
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
	}),
});

export const {
	useGetMeQuery,
	useRegisterMutation,
	useLoginMutation,
	useLogoutMutation,
} = authApi;
