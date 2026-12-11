import type { ProductOffer } from '../../api/catalog';
import { formatPrice } from '../../shared';

export default function BestOffer({ offers }: { offers: ProductOffer[] }) {
	if (offers.length === 0) return null;

	const best = offers.reduce((min, offer) => (offer.price_cents < min.price_cents ? offer : min), offers[0]);
	const rest = offers.filter((offer) => offer !== best);
	const restFrom = rest.length > 0 ? Math.min(...rest.map((offer) => offer.price_cents)) : null;

	return (
		<div className="mb-4 border border-badge bg-card p-4">
			<p className="text-2xl font-extrabold">{formatPrice(best.price_cents, best.currency)}</p>
			<div className="mt-3 flex gap-2">
				{/* Buy now and Add to cart are disabled until checkout ships in Phase 6 (see D58). */}
				<button
					type="button"
					disabled
					className="h-9 flex-1 cursor-not-allowed bg-accent text-sm font-extrabold text-on-accent opacity-60"
				>
					Buy now
				</button>
				<button
					type="button"
					disabled
					className="h-9 flex-1 cursor-not-allowed border border-badge text-sm font-extrabold opacity-60"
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
