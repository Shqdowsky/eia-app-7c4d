import { render, screen } from '@testing-library/react';
import { Provider } from 'react-redux';
import { expect, test, vi } from 'vitest';
import { makeStore } from '../../store/store';
import HealthStatus from './HealthStatus';

function renderWithFetch(fetchMock: () => Promise<Response>) {
	const mock = vi.fn<(request: Request) => Promise<Response>>(fetchMock);
	vi.stubGlobal('fetch', mock);
	render(
		<Provider store={makeStore()}>
			<HealthStatus />
		</Provider>,
	);
	return mock;
}

const json = (status: number, body: object) => () =>
	Promise.resolve(new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } }));

test('shows checking while the request is pending', () => {
	renderWithFetch(() => new Promise(() => {}));
	expect(screen.getByRole('status')).toHaveTextContent('API: checking…');
});

test('shows ok for a healthy response from /healthz', async () => {
	const fetchMock = renderWithFetch(json(200, { status: 'ok', db: 'ok' }));
	expect(await screen.findByText('API: ok')).toBeInTheDocument();
	expect(new URL(fetchMock.mock.calls[0][0].url).pathname).toBe('/healthz');
});

test('shows unavailable for a 503 with a JSON body', async () => {
	renderWithFetch(json(503, { status: 'error', db: 'error' }));
	expect(await screen.findByText('API: unavailable')).toBeInTheDocument();
});

test('shows unavailable on a network error', async () => {
	renderWithFetch(() => Promise.reject(new TypeError('Failed to fetch')));
	expect(await screen.findByText('API: unavailable')).toBeInTheDocument();
});
