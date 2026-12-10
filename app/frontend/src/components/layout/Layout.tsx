import { Outlet } from 'react-router';
import Footer from './Footer';
import Header from './Header';

export default function Layout() {
	return (
		<div className="relative isolate flex min-h-dvh flex-col">
			<a
				href="#main"
				className="sr-only bg-accent font-extrabold text-on-accent focus:not-sr-only focus:absolute focus:top-2 focus:left-2 focus:px-4 focus:py-2"
			>
				Skip to content
			</a>
			<Header />
			<main id="main" tabIndex={-1} className="mx-auto w-full max-w-page flex-1 px-4 py-8 outline-none">
				<Outlet />
			</main>
			<Footer />
		</div>
	);
}
