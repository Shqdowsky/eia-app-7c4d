import type { SearchSuggestion } from '../../api/catalog';
import { formatPrice, ProductCover } from '../../shared';
import { ClockIcon, CloseIcon } from './Icons';

export const optionId = (listId: string, index: number) => `${listId}-${index}`;

const ROW = 'flex cursor-pointer items-center gap-3 text-sm';
const rowState = (active: boolean) => (active ? 'bg-surface' : 'hover:bg-surface');
// mousedown, not click: the input must not lose focus (and close the list) first.
const pick = (action: () => void) => (event: React.MouseEvent) => {
	event.preventDefault();
	action();
};

interface ProductsProps {
	id: string;
	items: SearchSuggestion[];
	activeIndex: number;
	onPick: (suggestion: SearchSuggestion) => void;
}

export function ProductSuggestions({ id, items, activeIndex, onPick }: ProductsProps) {
	if (items.length === 0) return <p role="status" className="p-4 text-sm">No suggestions</p>;

	return (
		<ul id={id} role="listbox" aria-label="Suggestions">
			{items.map((item, index) => (
				<li
					key={item.id}
					id={optionId(id, index)}
					role="option"
					aria-selected={index === activeIndex}
					onMouseDown={pick(() => onPick(item))}
					className={`${ROW} min-h-[7rem] py-1 px-4 text-xs font-extrabold ${rowState(index === activeIndex)}`}
				>
					<ProductCover name={item.name} coverUrl={null} className="aspect-[18/25] w-[4.5rem] shrink-0 text-lg" />
					<div className="flex min-w-0 flex-1 flex-col items-start gap-1">
						<span className="rounded-pill border border-badge px-2 py-px text-badge">Digital key</span>
						<span className="line-clamp-2">{item.name}</span>
						{item.platform && <span className="font-normal text-fg-secondary">{item.platform}</span>}
					</div>
					<div className="shrink-0 text-right">
						<p className="text-fg-muted">From</p>
						<p className="text-lg">{formatPrice(item.price_from_cents, item.currency)}</p>
					</div>
				</li>
			))}
		</ul>
	);
}

interface RecentProps {
	id: string;
	items: string[];
	activeIndex: number;
	onPick: (term: string) => void;
	onRemove: (term: string) => void;
}

export function RecentSearches({ id, items, activeIndex, onPick, onRemove }: RecentProps) {
	return (
		<ul id={id} role="listbox" aria-label="Recent searches">
			{items.map((term, index) => (
				<li
					key={term}
					id={optionId(id, index)}
					role="option"
					aria-selected={index === activeIndex}
					onMouseDown={pick(() => onPick(term))}
					className={`${ROW} h-8 border-b border-fg/10 px-4 ${rowState(index === activeIndex)}`}
				>
					<ClockIcon />
					<span className="flex-1 truncate">{term}</span>
					<button
						type="button"
						aria-label={`Remove ${term} from recent searches`}
						onMouseDown={(event) => {
							event.stopPropagation();
							pick(() => onRemove(term))(event);
						}}
						className="cursor-pointer text-fg-muted hover:text-fg"
					>
						<CloseIcon />
					</button>
				</li>
			))}
		</ul>
	);
}
