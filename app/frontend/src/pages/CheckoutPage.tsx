import { useRef } from 'react';
import { Link } from 'react-router';
import { useGetCartQuery } from '../api/api';
import { CartLines, CartStatus, EmptyCart } from '../features/cart';
import { formatPrice } from '../shared';

const PROCEED = 'flex h-9 w-full items-center justify-center bg-accent font-extrabold text-on-accent';

export default function CheckoutPage() {
	const { data, isError, refetch } = useGetCartQuery();
	const heading = useRef<HTMLHeadingElement>(null);

	if (!data) return <CartStatus isError={isError} onRetry={() => void refetch()} />;

	const empty = data.items.length === 0;
	const total = formatPrice(data.total_cents, data.currency);

	return (
		<div className={`grid items-start gap-5 ${empty ? '' : 'lg:grid-cols-[minmax(0,1fr)_27.75rem]'}`}>
			<section aria-labelledby="cart-title" className={empty ? '' : 'bg-surface-deep p-4 lg:p-5'}>
				{/* Stays in place when the cart empties, so it can take focus after the last removal. */}
				<h1 ref={heading} id="cart-title" tabIndex={-1} className={empty ? 'sr-only' : 'mb-4 text-2xl font-extrabold'}>
					My cart
				</h1>
				{empty ? (
					<EmptyCart page />
				) : (
					<CartLines items={data.items} soldBy large onRemoved={() => heading.current?.focus()} />
				)}
			</section>
			{!empty && (
				<section aria-labelledby="summary-title" className="bg-surface-deep p-4 lg:p-6">
					<h2 id="summary-title" className="mb-4 text-2xl font-extrabold">
						Summary
					</h2>
					{data.count > 0 ? (
						<Link to="/payment" className={PROCEED}>
							Proceed to checkout
						</Link>
					) : (
						<button type="button" disabled className={`${PROCEED} cursor-not-allowed opacity-60`}>
							Proceed to checkout
						</button>
					)}
					<p className="mt-3 flex justify-between gap-2 text-sm">
						{data.count} {data.count === 1 ? 'product' : 'products'}
						<span className="font-extrabold">{total}</span>
					</p>
					<p className="mt-4 flex items-center justify-between gap-2 border-t border-fg/15 pt-4 font-extrabold">
						Total:
						<span className="text-4xl">{total}</span>
					</p>
				</section>
			)}
		</div>
	);
}
