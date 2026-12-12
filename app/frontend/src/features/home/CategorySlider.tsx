import { useRef } from 'react';
import { Link } from 'react-router';
import { useGetHomeCategoriesQuery } from '../../api/api';
import { Chevron } from '../../shared';
import HomeBlock from './HomeBlock';
import { categoryIcons, GenericCategoryIcon } from './icons/categoryIcons';

const arrowClass = 'hidden shrink-0 cursor-pointer px-2 text-fg-muted hover:text-fg sm:block';

export default function CategorySlider() {
	const query = useGetHomeCategoriesQuery();
	const ref = useRef<HTMLUListElement>(null);

	function scroll(direction: 1 | -1) {
		ref.current?.scrollBy({ left: direction * (ref.current.clientWidth || 300) * 0.8, behavior: 'smooth' });
	}

	return (
		<HomeBlock query={query} heightClass="h-24" isEmpty={(data) => data.items.length === 0}>
			{({ items }) => (
				<div className="flex items-center">
					<button type="button" aria-label="Previous categories" className={arrowClass} onClick={() => scroll(-1)}>
						<Chevron className="-rotate-90" />
					</button>
					<ul ref={ref} className="flex flex-1 gap-4 overflow-x-auto scroll-smooth [scrollbar-width:none] lg:gap-1">
						{items.map((item) => {
							const Icon = categoryIcons[item.icon] ?? GenericCategoryIcon;
							const to = item.kind === 'type' ? `/store?product_type=${encodeURIComponent(item.value)}` : `/store?platform=${encodeURIComponent(item.value)}`;
							return (
								<li key={`${item.kind}-${item.value}`} className="shrink-0">
									<Link to={to} className="flex w-20 flex-col items-center gap-2 text-center text-xs font-extrabold">
										<span className="flex size-10 items-center justify-center">
											<Icon />
										</span>
										{item.label}
									</Link>
								</li>
							);
						})}
					</ul>
					<button type="button" aria-label="Next categories" className={arrowClass} onClick={() => scroll(1)}>
						<Chevron className="rotate-90" />
					</button>
				</div>
			)}
		</HomeBlock>
	);
}
