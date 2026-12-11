import type { ProductDetail } from '../../api/catalog';
import { ProductCover } from '../../shared';
import RegionCheck from './RegionCheck';

const badgeClass = 'rounded-pill border border-fg-muted px-2 text-fg-secondary';

// Renders two grid cells (cover, info); ProductPage's grid places them next to the offer card.
export default function ProductDetails({ product }: { product: ProductDetail }) {
	const { name, description, platform, region, genre, product_type, operating_systems, cover_url } = product;

	return (
		<>
			<div className="aspect-[2/3] w-40 lg:w-full">
				<ProductCover name={name} coverUrl={cover_url} className="size-full text-5xl" />
			</div>
			<div>
				<h1 className="text-2xl font-bold lg:text-3xl">{name}</h1>
				<div className="mt-3 flex flex-wrap gap-2 text-xs font-extrabold">
					{platform && <p className={badgeClass}>{platform}</p>}
					{region && <p className="text-region uppercase">{region}</p>}
					{genre && <p className={badgeClass}>{genre}</p>}
				</div>
				<p className="mt-3 text-sm text-fg-secondary">
					{product_type}
					{operating_systems.length > 0 && ` · ${operating_systems.join(', ')}`}
				</p>
				<p className="mt-4 whitespace-pre-line">{description}</p>
				<div className="mt-4 flex flex-col gap-3 border-t border-line pt-4">
					<RegionCheck region={region} />
					<div className="text-sm">
						<p className="font-bold">Digital key</p>
						<p className="text-fg-secondary">
							This is a digital edition of the product (CD-KEY). <span className="text-discount">Instant delivery</span>
						</p>
					</div>
					<div className="text-sm">
						<p className="font-bold">Instant refunds</p>
						<p className="text-fg-secondary">
							Unlike in other marketplaces, get an instant refund for unviewed keys, under the Vendor's refund terms.
						</p>
					</div>
				</div>
			</div>
		</>
	);
}
