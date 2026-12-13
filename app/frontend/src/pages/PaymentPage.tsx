import { useRef } from 'react';
import { Navigate } from 'react-router';
import { useGetCartQuery } from '../api/api';
import { CartLines, CartStatus } from '../features/cart';
import { formatPrice } from '../shared';

const METHODS = ['Credit or debit card', 'PayPal', 'Bank transfer'];

// Phase 6a: nothing can be paid yet, and there are no inputs for payment details (D116).
export default function PaymentPage() {
	const { data, isError, isFetching, refetch } = useGetCartQuery();
	const heading = useRef<HTMLHeadingElement>(null);

	// An empty cart that is still being read again may not stay empty.
	if (!data || (data.items.length === 0 && isFetching)) {
		return <CartStatus isError={isError} onRetry={() => void refetch()} />;
	}
	if (data.items.length === 0) return <Navigate to="/checkout" replace />;

	const total = formatPrice(data.total_cents, data.currency);

	return (
		<>
			<h1 ref={heading} tabIndex={-1} className="sr-only">
				Payment
			</h1>
			<div className="grid items-start gap-5 lg:grid-cols-[minmax(0,1fr)_34.75rem]">
				<fieldset>
					<legend className="sr-only">Payment method</legend>
					<div className="flex flex-col gap-3">
						{METHODS.map((method) => (
							<label key={method} className="flex min-h-20 cursor-pointer items-center justify-between gap-3 bg-surface-deep px-5 font-extrabold">
								{method}
								<input type="radio" name="method" className="size-5 shrink-0 cursor-pointer accent-accent" />
							</label>
						))}
					</div>
				</fieldset>
				<section aria-label="Order summary" className="bg-surface-deep p-4 lg:p-6">
					<CartLines items={data.items} soldBy onRemoved={() => heading.current?.focus()} />
					<p className="mt-4 flex justify-between gap-2 border-t border-fg/15 pt-4 text-sm">
						Sub-total
						<span className="font-extrabold">{total}</span>
					</p>
					<p className="mt-4 flex items-center justify-between gap-2 font-extrabold">
						Total:
						<span className="text-4xl">{total}</span>
					</p>
					<button type="button" disabled className="mt-4 h-9 w-full cursor-not-allowed bg-accent font-extrabold text-on-accent opacity-60">
						Pay
					</button>
					<p className="mt-3 text-sm text-fg-secondary">Demo site, not the real Eneba. No payment is taken.</p>
				</section>
			</div>
		</>
	);
}
