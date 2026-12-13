import { Link } from 'react-router';

// The empty state of the header dropdown and, with `page`, of the larger cart page.
export default function EmptyCart({ page = false, onLeave }: { page?: boolean; onLeave?: () => void }) {
	return (
		<div className="flex flex-col items-center gap-2 px-4 py-6 text-center">
			<svg aria-hidden="true" viewBox="0 0 24 24" fill="currentColor" className="size-8 text-fg-muted">
				<path fillRule="evenodd" d="M12 2a10 10 0 1 0 0 20 10 10 0 0 0 0-20Zm-1.5 8h3v8h-3v-8ZM12 5.5a1.75 1.75 0 1 1 0 3.5 1.75 1.75 0 0 1 0-3.5Z" />
			</svg>
			<p className={`font-extrabold ${page ? 'text-2xl' : 'text-lg'}`}>Your cart is empty.</p>
			<p className="text-xs text-fg-muted">Products you add will show up here.</p>
			<Link
				to="/store"
				onClick={onLeave}
				className={`font-extrabold ${page ? 'flex h-7 items-center bg-accent px-3 text-[0.9375rem] text-on-accent' : 'text-sm text-accent hover:underline'}`}
			>
				Go to the Store
			</Link>
		</div>
	);
}
