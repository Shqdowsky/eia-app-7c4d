import type { RouteObject } from 'react-router';
import Layout from '../components/layout/Layout';
import AuthPage from '../pages/AuthPage';
import CheckoutLayout from '../pages/CheckoutLayout';
import CheckoutPage from '../pages/CheckoutPage';
import HomePage from '../pages/HomePage';
import NotFoundPage from '../pages/NotFoundPage';
import OrderKeysPage from '../pages/OrderKeysPage';
import OrderPage from '../pages/OrderPage';
import OrdersPage from '../pages/OrdersPage';
import PaymentPage from '../pages/PaymentPage';
import ProductPage from '../pages/ProductPage';
import StorePage from '../pages/StorePage';
import RequireAuth from './RequireAuth';

export const routes: RouteObject[] = [
	// No site header here. The keys give each page its own form state.
	{ path: '/login', element: <AuthPage key="login" mode="login" /> },
	{ path: '/register', element: <AuthPage key="register" mode="register" /> },
	{
		element: <CheckoutLayout />,
		children: [
			{ path: '/checkout', element: <CheckoutPage /> },
			{
				element: <RequireAuth />,
				children: [
					{ path: '/payment', element: <PaymentPage /> },
					{ path: '/orders/:id/keys', element: <OrderKeysPage /> },
				],
			},
		],
	},
	{
		element: <Layout />,
		children: [
			{ path: '/', element: <HomePage /> },
			{ path: '/store', element: <StorePage /> },
			{ path: '/products/:slug', element: <ProductPage /> },
			{
				element: <RequireAuth />,
				children: [
					{ path: '/orders', element: <OrdersPage /> },
					{ path: '/orders/:id', element: <OrderPage /> },
				],
			},
			{ path: '*', element: <NotFoundPage /> },
		],
	},
];
