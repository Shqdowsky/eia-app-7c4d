import { Link } from 'react-router';

export default function HomePage() {
	return (
		<>
			<h1 className="text-2xl font-bold lg:text-4xl">Digital game keys</h1>
			<p className="mt-2 text-fg-secondary">Compare offers on games, software and gift cards.</p>
			<Link to="/store" className="mt-6 inline-block bg-accent px-6 py-2 text-sm font-extrabold text-on-accent">
				Browse the store
			</Link>
		</>
	);
}
