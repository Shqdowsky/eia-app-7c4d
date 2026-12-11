import { useState } from 'react';
import type { FilterValue } from '../../../api/catalog';
import { Chevron } from '../../../shared';
import FilterBlock from './FilterBlock';

const COLLAPSED = 8;

interface Props {
	title: string;
	options: FilterValue[];
	selected: string[];
	onChange: (selected: string[]) => void;
}

export default function FilterGroup({ title, options, selected, onChange }: Props) {
	const [expanded, setExpanded] = useState(false);
	const shown = expanded
		? options
		: options.filter((option, index) => index < COLLAPSED || selected.includes(option.value));
	const more = options.length - shown.length;

	return (
		<FilterBlock title={title} selected={selected.length}>
			<ul>
				{shown.map(({ value, count }) => (
					<li key={value} className="mb-2">
						<label className="flex cursor-pointer items-center gap-3 py-0.5 text-sm font-semibold">
							<span className="relative size-4 shrink-0">
								<input
									type="checkbox"
									checked={selected.includes(value)}
									onChange={(event) =>
										onChange(
											event.target.checked ? [...selected, value] : selected.filter((item) => item !== value),
										)
									}
									className="peer size-4 cursor-pointer appearance-none rounded-sm border-2 border-fg/70 checked:border-accent checked:bg-accent"
								/>
								<span
									aria-hidden="true"
									className="pointer-events-none absolute top-[0.3125rem] left-[0.28125rem] h-[0.4375rem] w-[0.6875rem] -rotate-45 border-b-2 border-l-2 border-surface-deep opacity-0 peer-checked:opacity-100"
								/>
							</span>
							<span className="flex-1">{value}</span>
							<span className="text-fg/70">{count}</span>
						</label>
					</li>
				))}
			</ul>
			{options.length > COLLAPSED && (expanded || more > 0) && (
				<button
					type="button"
					aria-expanded={expanded}
					onClick={() => setExpanded(!expanded)}
					className="flex cursor-pointer items-center gap-1 pt-1 text-sm font-extrabold text-accent"
				>
					{expanded ? 'Show less' : `${more} more`}
					<span className="sr-only"> {title} options</span>
					<Chevron className={expanded ? '' : 'rotate-180'} />
				</button>
			)}
		</FilterBlock>
	);
}
