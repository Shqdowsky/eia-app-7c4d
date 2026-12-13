import { useRef, useState } from 'react';
import { Link } from 'react-router';
import type { HomeProducts } from '../../api/catalog';
import { Chevron, ProductCard } from '../../shared';
import HomeBlock from './HomeBlock';
import Section, { outlineButtonClass } from './Section';

// Five cards fill the 1200px row; more than that scrolls, with a sixth card peeking in.
const PER_ROW = 5;

const arrowClass =
	'absolute top-[6.875rem] z-10 hidden size-[3rem] cursor-pointer items-center justify-center bg-white/75 text-black opacity-0 group-hover/row:opacity-100 focus-visible:opacity-100 disabled:hidden sm:flex';

interface Props {
	heading: string;
	query: { data?: HomeProducts; isError: boolean; refetch: () => void };
	to: string;
	linkLabel?: string;
	band?: boolean;
}

export default function ProductSlider({ heading, query, to, linkLabel = 'Show all', band }: Props) {
	const ref = useRef<HTMLUListElement>(null);
	const [edges, setEdges] = useState({ start: true, end: false });

	function onScroll() {
		const list = ref.current!;
		setEdges({ start: list.scrollLeft <= 0, end: list.scrollLeft + list.clientWidth >= list.scrollWidth - 1 });
	}

	function scroll(direction: 1 | -1) {
		ref.current?.scrollBy({ left: direction * ref.current.clientWidth, behavior: 'smooth' });
	}

	return (
		<HomeBlock query={query} heightClass="h-96" isEmpty={(data) => data.items.length === 0}>
			{({ items }) => {
				const slides = items.length > PER_ROW;
				return (
					<Section heading={heading} band={band}>
						<div className="group/row relative mt-6">
							<ul
								ref={ref}
								onScroll={onScroll}
								className={`grid snap-x snap-mandatory grid-flow-col auto-cols-[45%] gap-2 overflow-x-auto [scrollbar-width:none] sm:auto-cols-[12.5rem] sm:gap-4 ${slides ? '' : 'lg:grid-flow-row lg:grid-cols-5'}`}
							>
								{items.map((product) => (
									<li key={product.id} className="snap-start">
										<ProductCard product={product} />
									</li>
								))}
							</ul>
							{slides && (
								<>
									<button type="button" aria-label={`Previous: ${heading}`} disabled={edges.start} onClick={() => scroll(-1)} className={`${arrowClass} left-0`}>
										<Chevron className="-rotate-90" />
									</button>
									<button type="button" aria-label={`Next: ${heading}`} disabled={edges.end} onClick={() => scroll(1)} className={`${arrowClass} right-0`}>
										<Chevron className="rotate-90" />
									</button>
								</>
							)}
						</div>
						<div className="mt-8 flex justify-center">
							<Link to={to} aria-label={`${linkLabel}: ${heading}`} className={outlineButtonClass}>
								{linkLabel}
							</Link>
						</div>
					</Section>
				);
			}}
		</HomeBlock>
	);
}
