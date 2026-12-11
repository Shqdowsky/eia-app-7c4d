import { useState } from 'react';
import { useGetFiltersQuery } from '../../api/api';
import { countryFitsRegion } from './countryFitsRegion';

const DEFAULT_COUNTRY = 'Lithuania';

function Tick() {
	return (
		<span aria-hidden="true" className="text-discount">
			✓
		</span>
	);
}

function Cross() {
	return (
		<span aria-hidden="true" className="text-danger">
			✕
		</span>
	);
}

export default function RegionCheck({ region }: { region: string }) {
	const { data, isLoading } = useGetFiltersQuery();
	const [chosenCountry, setChosenCountry] = useState<string | null>(null);

	if (isLoading) return null;

	if (region === 'Global') {
		return (
			<p className="flex items-center gap-2 text-sm">
				<Tick />
				Works in every country
			</p>
		);
	}

	const countries = data?.countries ?? [];
	const country =
		chosenCountry ?? (countries.some((c) => c.value === DEFAULT_COUNTRY) ? DEFAULT_COUNTRY : (countries[0]?.value ?? ''));
	const fits = countryFitsRegion(region, country);

	return (
		<div className="text-sm">
			<p className="flex items-center gap-2 font-bold">
				{fits ? <Tick /> : <Cross />}
				{region}
			</p>
			<label className="mt-1 flex items-center gap-2 text-fg-secondary">
				Check region restrictions
				<select
					aria-label="Country"
					value={country}
					onChange={(event) => setChosenCountry(event.target.value)}
					className="eneba-select"
				>
					{countries.map(({ value }) => (
						<option key={value} value={value}>
							{value}
						</option>
					))}
				</select>
			</label>
		</div>
	);
}
