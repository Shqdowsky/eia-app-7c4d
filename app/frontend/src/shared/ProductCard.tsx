import { Link } from 'react-router';
import type { ProductSummary } from '../api/catalog';
import { formatPrice } from './formatPrice';
import ProductCover from './ProductCover';

export default function ProductCard({ product }: { product: ProductSummary }) {
	const { slug, name, platform, region, cover_url, price_from_cents, currency, offers_count } = product;

	return (
		// One link for the whole card (D59): aria-label makes its accessible name the product
		// name alone, not every badge and price concatenated.
		<Link to={`/products/${slug}`} aria-label={name} className="group block h-full overflow-hidden border border-badge bg-card">
			{/* On hover or focus the content slides up and uncovers the button under it. */}
			<div className="relative flex h-full flex-col transition-transform duration-200 group-hover:-translate-y-[3.125rem] group-focus-visible:-translate-y-[3.125rem] motion-reduce:transition-none">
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
				<span aria-hidden="true" className="absolute inset-x-3 top-full flex h-7 items-center justify-center bg-accent text-[0.9375rem] font-extrabold text-on-accent">
					View offers
				</span>
			</div>
		</Link>
	);
}
