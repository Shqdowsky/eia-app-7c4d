import { render } from '@testing-library/react';
import { Provider } from 'react-redux';
import { createMemoryRouter, RouterProvider } from 'react-router';
import { routes } from '../router/routes';
import { makeStore } from '../store/store';

export function renderRoute(path = '/') {
	return render(
		<Provider store={makeStore()}>
			<RouterProvider router={createMemoryRouter(routes, { initialEntries: [path] })} />
		</Provider>,
	);
}
