import { api } from '../../api/base';

export interface Health {
	status: 'ok' | 'error';
	db: 'ok' | 'error';
}

export const healthApi = api.injectEndpoints({
	endpoints: (build) => ({
		getHealth: build.query<Health, void>({
			query: () => 'healthz',
		}),
	}),
});

export const {
	useGetHealthQuery,
} = healthApi;
