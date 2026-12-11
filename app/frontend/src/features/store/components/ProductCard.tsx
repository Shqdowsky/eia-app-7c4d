import type { ProductSummary } from '../../../api/catalog';
import { formatPrice } from '../utils/formatPrice';

function hue(name: string) {
	return [...name].reduce((sum, letter) => (sum * 31 + letter.charCodeAt(0)) % 360, 0);
}

function initials(name: string) {
	const firsts = name.split(/[\s:-]+/).map((word) => word.match(/[\p{L}\p{N}]/u)?.[0] ?? '');
	return firsts.join('').slice(0, 3).toUpperCase();
}

export default function ProductCard({ product }: { product: ProductSummary }) {
	const { name, platform, region, genre, cover_url, price_from_cents, currency, offers_count } = product;

	return (
		<article className="flex h-full flex-col border border-badge bg-card">
			<div className="relative aspect-3/4">
				{cover_url ? (
					<img src={cover_url} alt="" loading="lazy" className="size-full object-cover" />
				) : (
					<div
						aria-hidden="true"
						className="flex size-full items-center justify-center text-4xl font-extrabold"
						style={{ backgroundColor: `hsl(${hue(name)} 45% 30%)` }}
					>
						{initials(name)}
					</div>
				)}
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
		</article>
	);
}
