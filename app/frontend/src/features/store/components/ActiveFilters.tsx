import type { ListKey } from '../../../api/catalog';
import { formatPrice } from '../../../shared';
import { useStoreParams } from '../hooks/useStoreParams';

const LABELS: Record<ListKey, string> = {
	product_type: 'Type',
	os: 'Operating system',
	platform: 'Platform',
	genre: 'Genre',
	region: 'Region',
	country: 'Country',
};

const CHIP = 'flex h-[1.875rem] items-center gap-2 rounded-pill bg-surface-deep pr-1 pl-3 text-sm font-extrabold';

function Chip({ label, value, onRemove, removeLabel }: { label: string; value: string; onRemove: () => void; removeLabel: string }) {
	return (
		<li className={CHIP}>
			<span>
				<span className="text-fg-secondary">{label}:</span> {value}
			</span>
			<button
				type="button"
				aria-label={removeLabel}
				onClick={onRemove}
				className="flex size-5 cursor-pointer items-center justify-center rounded-full text-fg-secondary hover:text-fg"
			>
				✕
			</button>
		</li>
	);
}

function priceText(min: number | undefined, max: number | undefined) {
	if (min !== undefined && max !== undefined) return `${formatPrice(min, 'EUR')} - ${formatPrice(max, 'EUR')}`;
	return min !== undefined ? `from ${formatPrice(min, 'EUR')}` : `up to ${formatPrice(max ?? 0, 'EUR')}`;
}

// Everything the user has chosen, as removable chips above the results.
export default function ActiveFilters() {
	const { params, update, clearAll, activeFilters } = useStoreParams();
	if (!params.q && activeFilters === 0) return null;

	return (
		<div role="group" aria-label="Chosen filters" className="mb-4 flex flex-wrap items-center gap-x-4 gap-y-2">
			<ul aria-label="Active filters" className="flex flex-wrap items-center gap-2">
				{params.q && (
					<Chip label="Text" value={params.q} removeLabel="Remove text filter" onRemove={() => update({ q: '' })} />
				)}
				{(Object.keys(LABELS) as ListKey[]).flatMap((key) =>
					params[key].map((value) => (
						<Chip
							key={`${key}:${value}`}
							label={LABELS[key]}
							value={value}
							removeLabel={`Remove ${LABELS[key]} ${value}`}
							onRemove={() => update({ [key]: params[key].filter((item) => item !== value) })}
						/>
					)),
				)}
				{(params.price_min !== undefined || params.price_max !== undefined) && (
					<Chip
						label="Price"
						value={priceText(params.price_min, params.price_max)}
						removeLabel="Remove Price filter"
						onRemove={() => update({ price_min: undefined, price_max: undefined })}
					/>
				)}
			</ul>
			<button type="button" onClick={clearAll} className="cursor-pointer text-sm font-semibold text-accent hover:underline">
				Clear all
			</button>
		</div>
	);
}
