import { useRef, useState } from 'react';
import { Navigate } from 'react-router';
import { useCheckoutMutation, useGetCartQuery } from '../api/api';
import { METHOD_NAMES, type CheckoutRequest, type PaymentMethod } from '../api/orders';
import { cartErrorCode, CartLines, CartStatus } from '../features/cart';
import { formatPrice } from '../shared';

const METHODS = Object.keys(METHOD_NAMES) as PaymentMethod[];
const TEST_CARDS = [
	{ value: 'success', label: 'Test card: payment succeeds' },
	{ value: 'declined', label: 'Test card: payment is declined' },
] as const;
const RADIO = 'size-5 shrink-0 cursor-pointer accent-accent';

const ERRORS: Record<string, string> = {
	payment_declined: 'The payment was declined. Nothing was charged.',
	cart_changed: 'Your cart or a price changed, so nothing was paid. Check the summary and pay again.',
	cart_empty: 'There was nothing in your cart that could be bought, so nothing was paid.',
};

// Payment is simulated, and there are no inputs for card or account details (D116, D122).
export default function PaymentPage() {
	const { data, isError, isFetching, refetch } = useGetCartQuery();
	const [checkout, { data: order, error, isLoading, isUninitialized, reset }] = useCheckoutMutation();
	const [method, setMethod] = useState<PaymentMethod>();
	const [testCard, setTestCard] = useState<NonNullable<CheckoutRequest['test_card']>>('success');
	const heading = useRef<HTMLHeadingElement>(null);

	// Comes first: the bought cart is empty by now.
	if (order) return <Navigate to={`/orders/${order.id}/keys`} replace />;
	// An empty cart that is still being read again may not stay empty.
	if (!data || (data.items.length === 0 && isFetching && isUninitialized)) {
		return <CartStatus isError={isError} onRetry={() => void refetch()} />;
	}
	// After "Pay" the page stays, to show what happened.
	if (data.items.length === 0 && isUninitialized) return <Navigate to="/checkout" replace />;

	const total = formatPrice(data.total_cents, data.currency);
	const busy = isLoading || isFetching;

	function pay() {
		if (!method || busy) return;
		void checkout({
			method,
			...(method === 'card' && { test_card: testCard }),
			expected_total_cents: data!.total_cents,
		});
	}

	return (
		<>
			<h1 ref={heading} tabIndex={-1} className="sr-only">
				Payment
			</h1>
			<div className="grid items-start gap-5 lg:grid-cols-[minmax(0,1fr)_34.75rem]">
				<fieldset>
					<legend className="sr-only">Payment method</legend>
					<div className="flex flex-col gap-3">
						{METHODS.map((value) => (
							<div key={value} className="bg-surface-deep">
								<label className="flex min-h-20 cursor-pointer items-center justify-between gap-3 px-5 font-extrabold">
									{METHOD_NAMES[value]}
									<input
										type="radio"
										name="method"
										checked={method === value}
										onChange={() => {
											setMethod(value);
											reset();
										}}
										className={RADIO}
									/>
								</label>
								{value === 'card' && method === 'card' && (
									<fieldset className="border-t border-fg/15 px-5 py-3">
										<legend className="sr-only">Test card</legend>
										{TEST_CARDS.map((card) => (
											<label key={card.value} className="flex cursor-pointer items-center gap-3 py-2 text-sm font-semibold">
												<input
													type="radio"
													name="test-card"
													checked={testCard === card.value}
													onChange={() => {
														setTestCard(card.value);
														reset();
													}}
													className={RADIO}
												/>
												{card.label}
											</label>
										))}
									</fieldset>
								)}
							</div>
						))}
					</div>
				</fieldset>
				<section aria-label="Order summary" className="bg-surface-deep p-4 lg:p-6">
					<CartLines
						items={data.items}
						soldBy
						onRemoved={() => {
							reset();
							heading.current?.focus();
						}}
					/>
					<p className="mt-4 flex justify-between gap-2 border-t border-fg/15 pt-4 text-sm">
						Sub-total
						<span className="font-extrabold">{total}</span>
					</p>
					<p className="mt-4 flex items-center justify-between gap-2 font-extrabold">
						Total:
						<span className="text-4xl">{total}</span>
					</p>
					{error && (
						<p role="alert" className="mt-4 bg-danger px-3 py-2 text-sm font-semibold">
							{ERRORS[cartErrorCode(error) ?? ''] ?? 'Could not complete the payment. Check My orders before trying again.'}
						</p>
					)}
					{/* aria-disabled while sending, so the button keeps keyboard focus. */}
					<button
						type="button"
						disabled={!method || data.count === 0}
						aria-disabled={busy || undefined}
						onClick={pay}
						className="mt-4 h-9 w-full cursor-pointer bg-accent font-extrabold text-on-accent disabled:cursor-not-allowed disabled:opacity-60 aria-disabled:cursor-wait aria-disabled:opacity-60"
					>
						Pay
					</button>
					<p className="mt-3 text-sm text-fg-secondary">Demo site, not the real Eneba. No payment is taken.</p>
				</section>
			</div>
		</>
	);
}
