import { createApi, fetchBaseQuery } from '@reduxjs/toolkit/query/react';

export interface Health {
	status: 'ok' | 'error';
	db: 'ok' | 'error';
}

export const api = createApi({
	reducerPath: 'api',
	baseQuery: fetchBaseQuery({ baseUrl: '/' }),
	endpoints: (build) => ({
		getHealth: build.query<Health, void>({
			query: () => 'healthz',
		}),
	}),
});

export const { useGetHealthQuery } = api;
