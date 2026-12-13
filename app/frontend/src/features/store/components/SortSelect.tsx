import type { SortValue } from '../../../api/catalog';

const LABELS: Record<SortValue, string> = {
	relevance: 'Relevance',
	popularity: 'Popularity',
	newest: 'Newest',
	price_asc: 'Price: low to high',
	price_desc: 'Price: high to low',
};

interface Props {
	value: SortValue;
	onChange: (sort: SortValue) => void;
	// Relevance only exists for a text search.
	hasQuery?: boolean;
}

export default function SortSelect({ value, onChange, hasQuery = false }: Props) {
	return (
		<label className="flex items-center gap-2 text-sm">
			Sort by
			<select
				value={value}
				onChange={(event) => onChange(event.target.value as SortValue)}
				className="h-8 cursor-pointer bg-surface-deep px-2 font-extrabold"
			>
				{Object.entries(LABELS)
					.filter(([sort]) => hasQuery || sort !== 'relevance')
					.map(([sort, label]) => (
						<option key={sort} value={sort}>
							{label}
						</option>
					))}
			</select>
		</label>
	);
}
