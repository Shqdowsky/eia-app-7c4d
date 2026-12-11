import { useState } from 'react';
import { useGetFiltersQuery } from '../../../api/api';
import CountrySelect from './CountrySelect';
import FilterBlock from './FilterBlock';
import FilterGroup from './FilterGroup';
import PriceInput from './PriceInput';
import { useStoreParams } from '../hooks/useStoreParams';

const GROUPS = [
	['product_type', 'product_types', 'Type'],
	['os', 'operating_systems', 'Operating system'],
	['platform', 'platforms', 'Platforms'],
	['genre', 'genres', 'Genres'],
	['region', 'regions', 'Regions'],
] as const;

export default function FilterSidebar() {
	const [open, setOpen] = useState(false);
	const { params, update, clearFilters, activeFilters } = useStoreParams();
	const { data, isError, refetch } = useGetFiltersQuery(params.q);

	return (
		<aside aria-label="Filters">
			<button
				type="button"
				aria-expanded={open}
				aria-controls="filter-panel"
				onClick={() => setOpen(!open)}
				className="cursor-pointer rounded-pill bg-surface-deep px-4 py-2 font-extrabold lg:hidden"
			>
				Filters{activeFilters > 0 && ` (${activeFilters})`}
			</button>
			<div id="filter-panel" className={`mt-3 lg:mt-0 lg:block ${open ? '' : 'hidden'}`}>
				<FilterBlock title="Price range (EUR)">
					<div className="flex items-center gap-2">
						<PriceInput label="From" cents={params.price_min} onCommit={(price_min) => update({ price_min })} />
						<span aria-hidden="true">-</span>
						<PriceInput label="To" cents={params.price_max} onCommit={(price_max) => update({ price_max })} />
					</div>
				</FilterBlock>

				{data && data.countries.length > 0 && (
					<CountrySelect
						options={data.countries}
						selected={params.country}
						onChange={(country) => update({ country })}
					/>
				)}
				{data &&
					GROUPS.map(
						([param, list, title]) =>
							data[list].length > 0 && (
								<FilterGroup
									key={param}
									title={title}
									options={data[list]}
									selected={params[param]}
									onChange={(selected) => update({ [param]: selected })}
								/>
							),
					)}
				{!data && !isError && <p className="bg-surface px-4 py-3 text-sm">Loading filters…</p>}
				{isError && (
					<div className="bg-surface px-4 py-3 text-sm">
						<p>Filters could not be loaded.</p>
						<button type="button" onClick={refetch} className="cursor-pointer font-extrabold text-accent">
							Reload filters
						</button>
					</div>
				)}

				{activeFilters > 0 && (
					<button
						type="button"
						onClick={clearFilters}
						className="mt-3 w-full cursor-pointer text-accent hover:underline"
					>
						Clear all
					</button>
				)}
			</div>
		</aside>
	);
}
