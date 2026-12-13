import { Provider } from 'react-redux';
import { flushSync } from 'react-dom';
import { createBrowserRouter, RouterProvider } from 'react-router';
import { routes } from './router/routes';
import { makeStore } from './store/store';

const store = makeStore();
const router = createBrowserRouter(routes);

export default function App() {
	return (
		<Provider store={store}>
			<RouterProvider router={router} flushSync={(callback) => void flushSync(callback)} />
		</Provider>
	);
}
