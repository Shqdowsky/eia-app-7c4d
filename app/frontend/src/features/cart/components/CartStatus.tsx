// Shown while there is no cart to show: loading, or a failed first load.
export default function CartStatus({ isError, onRetry }: { isError: boolean; onRetry: () => void }) {
	if (!isError) return <p role="status">Loading your cart…</p>;
	return (
		<div role="alert">
			<p className="mb-4">Could not load your cart.</p>
			<button type="button" onClick={onRetry} className="cursor-pointer border border-fg px-4 py-2 font-extrabold">
				Try again
			</button>
		</div>
	);
}
