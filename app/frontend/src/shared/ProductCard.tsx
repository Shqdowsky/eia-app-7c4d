import { Link } from 'react-router';
import type { ProductSummary } from '../api/catalog';
import { formatPrice } from './formatPrice';
import ProductCover from './ProductCover';

export default function ProductCard({ product }: { product: ProductSummary }) {
	const { slug, name, platform, region, genre, cover_url, price_from_cents, currency, offers_count } = product;

	return (
		// One link for the whole card (D59): aria-label makes its accessible name the product
		// name alone, not every badge and price concatenated.
		<Link to={`/products/${slug}`} aria-label={name} className="flex h-full flex-col border border-badge bg-card">
			<div className="relative aspect-3/4">
				<ProductCover name={name} coverUrl={cover_url} className="size-full text-4xl" />
				{platform && (
					<p className="absolute inset-x-0 bottom-0 bg-black/55 py-1 text-center text-xs font-extrabold">
						{platform}
					</p>
				)}
			</div>
			<div className="flex flex-1 flex-col items-start gap-1 p-3 text-xs font-extrabold">
				<h2 className="line-clamp-2" title={name}>
					{name}
				</h2>
				{region && <p className="text-region uppercase">{region}</p>}
				{genre && <p className="rounded-pill border border-fg-muted px-2 text-fg-secondary">{genre}</p>}
				<p className="mt-auto pt-1 text-fg-muted">From</p>
				<p className="text-2xl">{formatPrice(price_from_cents, currency)}</p>
				<p className="text-fg-secondary">
					{offers_count} {offers_count === 1 ? 'offer' : 'offers'}
				</p>
			</div>
		</Link>
	);
}
