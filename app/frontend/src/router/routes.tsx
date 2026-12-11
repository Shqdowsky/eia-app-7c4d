import type { RouteObject } from 'react-router';
import Layout from '../components/layout/Layout';
import HomePage from '../pages/HomePage';
import NotFoundPage from '../pages/NotFoundPage';
import ProductPage from '../pages/ProductPage';
import StorePage from '../pages/StorePage';

export const routes: RouteObject[] = [
	{
		element: <Layout />,
		children: [
			{ path: '/', element: <HomePage /> },
			{ path: '/store', element: <StorePage /> },
			{ path: '/products/:slug', element: <ProductPage /> },
			{ path: '*', element: <NotFoundPage /> },
		],
	},
];
