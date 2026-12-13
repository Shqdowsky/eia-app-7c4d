import { useEffect } from 'react';
import { Outlet, useLocation } from 'react-router';
import { CheckoutHeader } from '../features/cart';

// The cart, payment and key pages have the step header instead of the site header.
export default function CheckoutLayout() {
	const { pathname } = useLocation();

	useEffect(() => {
		window.scrollTo(0, 0);
	}, [pathname]);

	return (
		<div className="flex min-h-dvh flex-col">
			<CheckoutHeader step={pathname.startsWith('/orders') ? 3 : pathname.startsWith('/payment') ? 2 : 1} />
			<main className="mx-auto w-full max-w-page flex-1 px-4 py-8">
				<Outlet />
			</main>
		</div>
	);
}
