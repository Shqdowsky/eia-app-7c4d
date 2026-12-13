import type { ProductOffer } from '../../api/catalog';
import { formatPrice } from '../../shared';

interface Props {
	offers: ProductOffer[];
	onBuyNow: (offerId: number) => void;
	onAddToCart: (offerId: number) => void;
	// While an offer is being added. aria-disabled, so the pressed button keeps focus.
	busy: boolean;
}

export default function BestOffer({ offers, onBuyNow, onAddToCart, busy }: Props) {
	if (offers.length === 0) return null;

	const best = offers.reduce((min, offer) => (offer.price_cents < min.price_cents ? offer : min), offers[0]);
	const rest = offers.filter((offer) => offer !== best);
	const restFrom = rest.length > 0 ? Math.min(...rest.map((offer) => offer.price_cents)) : null;

	return (
		<div className="mb-4 border border-badge bg-card p-4">
			<p className="text-2xl font-extrabold">{formatPrice(best.price_cents, best.currency)}</p>
			<div className="mt-3 flex gap-2">
				<button
					type="button"
					aria-disabled={busy}
					onClick={() => onBuyNow(best.id)}
					className="h-9 flex-1 cursor-pointer bg-accent text-sm font-extrabold text-on-accent aria-disabled:cursor-wait aria-disabled:opacity-60"
				>
					Buy now
				</button>
				<button
					type="button"
					aria-disabled={busy}
					onClick={() => onAddToCart(best.id)}
					className="h-9 flex-1 cursor-pointer border border-badge text-sm font-extrabold hover:bg-fg/10 aria-disabled:cursor-wait aria-disabled:opacity-60"
				>
					Add to cart
				</button>
			</div>
			{restFrom !== null && (
				<a href="#offers" className="mt-3 block text-sm font-extrabold text-accent hover:underline">
					+{rest.length} offers from {formatPrice(restFrom, best.currency)}
				</a>
			)}
		</div>
	);
}
