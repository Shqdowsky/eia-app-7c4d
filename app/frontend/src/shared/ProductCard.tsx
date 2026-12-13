import { useCallback, useState } from 'react';
import { useDispatch } from 'react-redux';
import { Link } from 'react-router';
import { cartErrorMessage, openCartAdded, useAddCartItemMutation } from '../features/cart';
import { useLazyGetProductQuery, type ProductSummary } from './api/catalogApi';
import { formatPrice } from './formatPrice';
import ProductCover from './ProductCover';
import { useAutoDismiss } from './useAutoDismiss';

export default function ProductCard({ product }: { product: ProductSummary }) {
	const { slug, name, platform, region, cover_url, price_from_cents, currency, offers_count } = product;
	const [getProduct, { isFetching }] = useLazyGetProductQuery();
	const [addItem, { isLoading: adding }] = useAddCartItemMutation();
	const [error, setError] = useState('');
	const clearError = useCallback(() => setError(''), []);
	useAutoDismiss(error, clearError);
	const dispatch = useDispatch();
	const busy = isFetching || adding;
	const to = `/products/${slug}`;

	// The list has no offer ids, so the product is read on click and its cheapest offer is added.
	async function add() {
		if (busy) return;
		setError('');
		try {
			const { offers } = await getProduct(slug).unwrap();
			const [best] = offers.filter((offer) => offer.stock_count > 0).sort((a, b) => a.price_cents - b.price_cents);
			if (!best) return setError('This item is out of stock.');
			await addItem(best.id).unwrap();
			dispatch(openCartAdded());
		} catch (failure) {
			setError(cartErrorMessage(failure));
		}
	}

	return (
		// overflow-clip, not hidden: focusing a covered button must not scroll the card.
		<div className="group relative h-full overflow-clip border border-badge bg-card">
			{/* On hover or keyboard focus the content slides up and uncovers the buttons under it. */}
			<div className="relative h-full transition-transform duration-200 group-hover:-translate-y-[5.9375rem] group-has-focus-visible:-translate-y-[5.9375rem] motion-reduce:transition-none">
				{/* The card's link (D59): aria-label makes its accessible name the product name alone. */}
				<Link to={to} aria-label={name} className="flex h-full flex-col focus-visible:-outline-offset-2">
					<div className="relative aspect-3/4">
						<ProductCover name={name} coverUrl={cover_url} className="size-full text-4xl" />
						{platform && (
							<p className="absolute inset-x-0 bottom-0 bg-black/55 py-0.5 text-center text-2xs leading-4 font-extrabold">
								{platform}
							</p>
						)}
					</div>
					<div className="flex flex-1 flex-col items-start gap-1 p-3 text-xs font-extrabold">
						<h2 className="line-clamp-2 min-h-[2.25rem]" title={name}>
							{name}
						</h2>
						{region && <p className="text-region uppercase">{region}</p>}
						<p className="mt-auto pt-1 text-fg-muted">From</p>
						<p className="text-2xl">{formatPrice(price_from_cents, currency)}</p>
						<p className="text-discount">
							{offers_count} {offers_count === 1 ? 'offer' : 'offers'}
						</p>
					</div>
				</Link>
				<div className="absolute inset-x-3 top-full flex flex-col gap-2 text-[0.9375rem] font-extrabold">
					<button
						type="button"
						aria-label={`Add to cart: ${name}`}
						aria-disabled={busy}
						onClick={() => void add()}
						className="h-7 cursor-pointer bg-accent text-on-accent aria-disabled:cursor-wait aria-disabled:opacity-60"
					>
						Add to cart
					</button>
					{/* For the pointer only: the card's link already goes there. */}
					<Link to={to} aria-hidden="true" tabIndex={-1} className="flex h-7 items-center justify-center border border-fg hover:bg-fg/10">
						View offers
					</Link>
				</div>
			</div>
			{error && (
				<p role="alert" className="absolute inset-x-0 top-0 bg-danger px-3 py-2 text-sm font-semibold">
					{error}
				</p>
			)}
		</div>
	);
}
