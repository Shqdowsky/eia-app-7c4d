import { useCallback, useState } from 'react';
import { useRemoveCartItemMutation, useSetCartQuantityMutation, type CartItem } from '../api/cartApi';
import { formatPrice, ProductCover, useAutoDismiss } from '../../../shared';
import { cartErrorMessage } from '../utils/cartErrorMessage';

// aria-disabled, not disabled: a disabled button would drop keyboard focus.
const STEP = 'flex size-7 cursor-pointer items-center justify-center text-lg font-extrabold hover:text-accent aria-disabled:cursor-not-allowed aria-disabled:opacity-40 aria-disabled:hover:text-fg';

function unavailableText({ max_quantity }: CartItem) {
	return max_quantity > 0
		? `Unavailable: only ${max_quantity} left. Lower the quantity or remove it.`
		: 'Unavailable: this item is sold out. Remove it from your cart.';
}

interface Props {
	items: CartItem[];
	soldBy?: boolean;
	large?: boolean;
	// Called after a removal, so focus can leave the button that no longer exists.
	onRemoved?: () => void;
}

export default function CartLines({ items, soldBy = false, large = false, onRemoved }: Props) {
	const [setQuantity, { isLoading: saving }] = useSetCartQuantityMutation();
	const [remove, { isLoading: removing }] = useRemoveCartItemMutation();
	const [error, setError] = useState('');
	const clearError = useCallback(() => setError(''), []);
	useAutoDismiss(error, clearError);
	// One write at a time, so answers cannot arrive out of order.
	const busy = saving || removing;

	async function send(write: () => PromiseLike<{ error?: unknown }>, done?: () => void) {
		if (busy) return;
		setError('');
		const result = await write();
		if (result.error) setError(cartErrorMessage(result.error));
		else done?.();
	}

	return (
		<>
			{error && (
				<p role="alert" className="mb-3 bg-danger px-3 py-2 text-sm font-semibold">
					{error}
				</p>
			)}
			<ul className="flex flex-col gap-4">
				{items.map((item) => {
					const { offer_id, name, quantity, max_quantity, available } = item;
					const atMin = quantity <= 1 || max_quantity === 0;
					const atMax = quantity >= max_quantity;
					return (
						<li key={offer_id} className="flex gap-3">
							<div className={`aspect-[2/3] shrink-0 self-start ${large ? 'w-16 sm:w-24' : 'w-14'}`}>
								<ProductCover name={name} coverUrl={item.cover_url} className="size-full" />
							</div>
							<div className="min-w-0 flex-1">
								<div className="flex items-start gap-2">
									<div className="min-w-0 flex-1">
										<p className="text-sm font-bold">
											{soldBy && 'Sold by '}
											{item.seller_name}
										</p>
										<p className="font-extrabold break-words">{name}</p>
									</div>
									<button
										type="button"
										aria-label={`Remove ${name}`}
										aria-disabled={busy}
										onClick={() => void send(() => remove(offer_id), onRemoved)}
										className={STEP}
									>
										<svg aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" className="size-5">
											<path d="M3 6h18M8 6V3h8v3M5 6l1 15h12l1-15M10 10v7M14 10v7" />
										</svg>
									</button>
								</div>
								<div className={large ? 'sm:mt-3 sm:flex sm:items-center sm:gap-4' : ''}>
									<p className="flex-1 text-sm text-fg-secondary">Digital product</p>
									<div className={`flex items-center justify-between gap-3 ${large ? 'sm:gap-10' : ''}`}>
										<div className="flex items-center gap-1">
											<button
												type="button"
												aria-label={`Decrease quantity of ${name}`}
												aria-disabled={busy || atMin}
												onClick={() => {
													// A line above the stock goes straight down to it.
													if (!atMin) void send(() => setQuantity({ offerId: offer_id, quantity: Math.min(quantity - 1, max_quantity) }));
												}}
												className={STEP}
											>
												−
											</button>
											<span className="min-w-6 text-center font-bold">
												<span className="sr-only">Quantity: </span>
												{quantity}
											</span>
											<button
												type="button"
												aria-label={`Increase quantity of ${name}`}
												aria-disabled={busy || atMax}
												onClick={() => {
													if (!atMax) void send(() => setQuantity({ offerId: offer_id, quantity: quantity + 1 }));
												}}
												className={STEP}
											>
												+
											</button>
										</div>
										<p className={`font-extrabold ${available ? '' : 'text-fg-muted line-through'}`}>
											{formatPrice(item.line_total_cents, item.currency)}
										</p>
									</div>
								</div>
								{!available && <p className="mt-2 text-sm font-bold text-accent">{unavailableText(item)}</p>}
							</div>
						</li>
					);
				})}
			</ul>
		</>
	);
}
