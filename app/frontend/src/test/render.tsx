import { render } from '@testing-library/react';
import type { ReactElement } from 'react';
import { Provider } from 'react-redux';
import { createMemoryRouter, RouterProvider } from 'react-router';
import { routes } from '../router/routes';
import { makeStore } from '../store/store';

// For components that need the Redux store (e.g. an RTK Query hook) but no router.
export function renderWithStore(ui: ReactElement) {
	return render(<Provider store={makeStore()}>{ui}</Provider>);
}

export function renderRoute(path = '/') {
	const router = createMemoryRouter(routes, { initialEntries: [path] });
	return {
		router,
		...render(
			<Provider store={makeStore()}>
				<RouterProvider router={router} />
			</Provider>,
		),
	};
}
