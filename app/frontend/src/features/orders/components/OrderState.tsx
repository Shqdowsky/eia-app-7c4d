import type { FetchBaseQueryError } from '@reduxjs/toolkit/query';
import type { SerializedError } from '@reduxjs/toolkit';
import { Link } from 'react-router';
import { isNotFound } from '../../../api/base';

interface Props {
	error: FetchBaseQueryError | SerializedError | undefined;
	onRetry: () => void;
}

// Shown while there is no order to show: loading, unknown order, or a failed load.
export default function OrderState({ error, onRetry }: Props) {
	if (!error) return <p role="status">Loading your order…</p>;
	if (isNotFound(error)) {
		return (
			<div role="alert">
				<p className="mb-3 text-xl font-extrabold">Order not found</p>
				<Link to="/orders" className="font-semibold underline">
					Back to My orders
				</Link>
			</div>
		);
	}
	return (
		<div role="alert">
			<p className="mb-4">Could not load your order.</p>
			<button type="button" onClick={onRetry} className="cursor-pointer border border-current px-4 py-2 font-extrabold">
				Try again
			</button>
		</div>
	);
}
