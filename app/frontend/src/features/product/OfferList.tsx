import type { ProductOffer } from '../../api/catalog';
import { formatPrice } from '../../shared';

function byRatingThenPrice(a: ProductOffer, b: ProductOffer) {
	return b.seller_rating - a.seller_rating || a.price_cents - b.price_cents || a.id - b.id;
}

function OfferRow({ offer: { seller_name, seller_rating, price_cents, currency, stock_count } }: { offer: ProductOffer }) {
	return (
		<li className="flex items-center gap-3 bg-surface p-3">
			<div className="flex-1">
				<p className="font-extrabold">{seller_name}</p>
				<p className="text-sm text-fg-secondary">{seller_rating.toFixed(1)} / 5</p>
			</div>
			<div className="text-right text-sm">
				<p className="text-lg font-extrabold">{formatPrice(price_cents, currency)}</p>
				<p className="text-fg-muted">{stock_count} in stock</p>
			</div>
			{/* Buy now is disabled until checkout ships in Phase 6 (see D58). */}
			<button
				type="button"
				disabled
				className="h-8 shrink-0 cursor-not-allowed bg-accent px-4 text-xs font-extrabold text-on-accent opacity-60"
			>
				Buy now
			</button>
		</li>
	);
}

export default function OfferList({ offers }: { offers: ProductOffer[] }) {
	if (offers.length === 0) {
		return <p className="bg-surface p-4 text-sm">No sellers have this product in stock right now.</p>;
	}

	// The two best-rated sellers are shown first, as on the reference layout; the API's
	// own price-ascending order is kept for the rest.
	const recommended = [...offers].sort(byRatingThenPrice).slice(0, 2);
	const recommendedIds = new Set(recommended.map((offer) => offer.id));
	const others = offers.filter((offer) => !recommendedIds.has(offer.id));

	return (
		<div className="flex flex-col gap-4">
			<div>
				<h2 className="mb-2 font-extrabold">Recommended offers</h2>
				<ul className="flex flex-col gap-2">
					{recommended.map((offer) => (
						<OfferRow key={offer.id} offer={offer} />
					))}
				</ul>
			</div>
			{others.length > 0 && (
				<div>
					<h2 className="mb-2 font-extrabold">Other offers</h2>
					<ul className="flex flex-col gap-2">
						{others.map((offer) => (
							<OfferRow key={offer.id} offer={offer} />
						))}
					</ul>
				</div>
			)}
		</div>
	);
}
