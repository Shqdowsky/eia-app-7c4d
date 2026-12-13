import type { FilterValue } from '../../../api/catalog';
import { Chevron } from '../../../shared';
import FilterBlock from './FilterBlock';

interface Props {
	options: FilterValue[];
	selected: string[];
	onChange: (selected: string[]) => void;
}

export default function CountrySelect({ options, selected, onChange }: Props) {
	// The dropdown picks one country, but a shared link may carry several.
	const several = selected.length > 1;

	return (
		<FilterBlock title="Country">
			<div className="relative">
				<select
					aria-label="Country"
					value={several ? 'several' : (selected[0] ?? '')}
					onChange={(event) => onChange(event.target.value ? [event.target.value] : [])}
					className={`peer eneba-select ${selected.length ? 'text-fg' : 'text-fg-muted'}`}
				>
					<option value="">All countries</option>
					{several && (
						<option value="several" disabled>
							{selected.length} countries
						</option>
					)}
					{options.map(({ value }) => (
						<option key={value} value={value}>
							{value}
						</option>
					))}
				</select>
				<Chevron className="pointer-events-none absolute top-3 right-3 rotate-180 peer-open:rotate-0" />
			</div>
		</FilterBlock>
	);
}
