import { Link } from 'react-router';

// Own artwork: a magnifier with a question mark.
function Icon() {
	return (
		<svg aria-hidden="true" width="56" height="56" viewBox="0 0 56 56" fill="none" stroke="currentColor" strokeWidth="3" strokeLinecap="round">
			<circle cx="24" cy="24" r="16" className="text-fg-secondary" />
			<path d="m36 36 14 14" className="text-fg-secondary" />
			<path d="M19 19a5 5 0 1 1 7 4.6c-1.4.7-2 1.700-2 3.400M24 32.500v.5" className="text-region" />
		</svg>
	);
}

export default function NoMatch({ q }: { q: string }) {
	return (
		<div role="status" className="mx-auto flex max-w-[34.375rem] flex-col items-center gap-2 py-12 text-center">
			<Icon />
			<p className="mt-2 text-sm">Sorry, we could not find any match to:</p>
			<p className="text-lg font-extrabold break-all">{q}</p>
			<p className="text-sm text-fg-secondary">
				Please check your spelling, try different keywords, or browse our product catalog
			</p>
			<Link to="/store" className="mt-4 flex h-[1.75rem] items-center bg-accent px-6 text-sm font-extrabold text-on-accent">
				View popular products
			</Link>
		</div>
	);
}
