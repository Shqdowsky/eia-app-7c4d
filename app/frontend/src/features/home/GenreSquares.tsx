import { useState } from 'react';
import { Link } from 'react-router';
import { useGetHomeGenresQuery } from '../../api/api';
import HomeBlock from './HomeBlock';
import { GenericGenreIcon, genreIcons } from './icons/genreIcons';
import Section, { outlineButtonClass } from './Section';

const FIRST = 7;

export default function GenreSquares() {
	const query = useGetHomeGenresQuery();
	const [all, setAll] = useState(false);

	return (
		<HomeBlock query={query} heightClass="h-40" isEmpty={(data) => data.items.length === 0}>
			{({ items }) => (
				<Section heading="Browse by genre">
					<ul className="mt-6 grid grid-cols-3 gap-4 sm:grid-cols-4 lg:grid-cols-7">
						{(all ? items : items.slice(0, FIRST)).map((genre) => {
							const Icon = genreIcons[genre.value] ?? GenericGenreIcon;
							return (
								<li key={genre.value}>
									<Link
										to={`/store?genre=${encodeURIComponent(genre.value)}`}
										className="flex h-[8.75rem] flex-col items-center justify-between bg-[#7a4edf] p-2 text-center text-xs font-extrabold hover:brightness-110"
									>
										<span className="pt-1">{genre.count}</span>
										<span className="size-8">
											<Icon />
										</span>
										<span className="pb-1">{genre.value}</span>
									</Link>
								</li>
							);
						})}
					</ul>
					{!all && items.length > FIRST && (
						<div className="mt-8 flex justify-center">
							<button type="button" onClick={() => setAll(true)} className={outlineButtonClass}>
								Load more
							</button>
						</div>
					)}
				</Section>
			)}
		</HomeBlock>
	);
}
