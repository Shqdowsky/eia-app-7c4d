const WINDOW = 5;

interface Props {
	page: number;
	pageCount: number;
	onChange: (page: number) => void;
}

const buttonClass =
	'h-8 min-w-8 cursor-pointer border border-fg px-2 text-sm font-extrabold hover:bg-fg/10 disabled:cursor-default disabled:opacity-40 disabled:hover:bg-transparent';

export default function Pagination({ page, pageCount, onChange }: Props) {
	if (pageCount <= 1) return null;

	const first = Math.max(1, Math.min(page - Math.floor(WINDOW / 2), pageCount - WINDOW + 1));
	const pages = Array.from({ length: Math.min(WINDOW, pageCount) }, (_, index) => first + index);

	return (
		<nav aria-label="Pagination" className="mt-6 flex flex-wrap justify-center gap-2">
			<button type="button" className={buttonClass} disabled={page <= 1} onClick={() => onChange(page - 1)}>
				Previous
			</button>
			{pages.map((number) => (
				<button
					key={number}
					type="button"
					aria-label={`Page ${number}`}
					aria-current={number === page ? 'page' : undefined}
					onClick={() => onChange(number)}
					className={`${buttonClass} aria-[current=page]:border-accent aria-[current=page]:bg-accent aria-[current=page]:text-on-accent`}
				>
					{number}
				</button>
			))}
			<button type="button" className={buttonClass} disabled={page >= pageCount} onClick={() => onChange(page + 1)}>
				Next
			</button>
		</nav>
	);
}
