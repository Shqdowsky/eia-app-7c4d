import { useEffect, useId, useRef, useState, type KeyboardEvent, type SyntheticEvent } from 'react';
import { useLocation, useNavigate, useSearchParams } from 'react-router';
import { useSearchSuggestQuery } from '../../api/api';
import type { SearchSuggestion } from '../../api/catalog';
import { BackIcon, CloseIcon, SearchIcon } from './Icons';
import { optionId, ProductSuggestions, RecentSearches } from './SuggestionList';
import { useDebounced } from './useDebounced';
import { useRecentSearches } from './useRecentSearches';

const MIN_CHARS = 2;
const DEBOUNCE_MS = 250;
const iconButton = 'flex size-8 shrink-0 cursor-pointer items-center justify-center text-fg-secondary hover:text-fg';

export default function SearchBar() {
	const { pathname } = useLocation();
	const [searchParams] = useSearchParams();
	const navigate = useNavigate();
	const listId = useId();
	const inputRef = useRef<HTMLInputElement>(null);
	const { recent, add, remove } = useRecentSearches();

	// The field shows the q of the Store page.
	const urlQuery = pathname === '/store' ? (searchParams.get('q') ?? '') : '';
	const [text, setText] = useState(urlQuery);
	const [syncedQuery, setSyncedQuery] = useState(urlQuery);
	if (urlQuery !== syncedQuery) {
		setSyncedQuery(urlQuery);
		setText(urlQuery);
	}

	const [listOpen, setListOpen] = useState(false);
	const [activeIndex, setActiveIndex] = useState(-1);
	const [mobileOpen, setMobileOpen] = useState(false);

	const trimmed = text.trim();
	const debounced = useDebounced(trimmed, DEBOUNCE_MS).trim();
	const enabled = debounced.length >= MIN_CHARS;
	const { currentData, isFetching } = useSearchSuggestQuery(debounced, { skip: !enabled });
	const products = enabled && trimmed === debounced && !isFetching ? currentData?.items : undefined;
	const showProducts = listOpen && products !== undefined;
	const showRecent = listOpen && trimmed === '' && recent.length > 0;
	const rowCount = showProducts ? products.length : showRecent ? recent.length : 0;

	useEffect(() => {
		if (mobileOpen) inputRef.current?.focus();
	}, [mobileOpen]);

	if (pathname.startsWith('/checkout')) return null;

	function closeAll() {
		setListOpen(false);
		setActiveIndex(-1);
	}

	function finish() {
		closeAll();
		setMobileOpen(false);
	}

	function openProduct(suggestion: SearchSuggestion) {
		finish();
		navigate(`/products/${suggestion.slug}`);
	}

	function search(term: string) {
		finish();
		setText(term);
		add(term);
		navigate(`/store?${new URLSearchParams({ q: term })}`);
	}

	function submit(event: SyntheticEvent) {
		event.preventDefault();
		if (activeIndex >= 0 && showProducts) return openProduct(products[activeIndex]);
		if (activeIndex >= 0 && showRecent) return search(recent[activeIndex]);
		if (trimmed) search(trimmed);
	}

	function onKeyDown(event: KeyboardEvent<HTMLInputElement>) {
		if (event.key === 'ArrowDown' && rowCount) {
			event.preventDefault();
			setActiveIndex((activeIndex + 1) % rowCount);
		} else if (event.key === 'ArrowUp' && rowCount) {
			event.preventDefault();
			setActiveIndex((activeIndex - 1 + rowCount) % rowCount);
		} else if (event.key === 'Escape') {
			if (rowCount) closeAll();
			else setMobileOpen(false);
		}
	}

	const expanded = showProducts || showRecent;

	return (
		<>
			<button
				type="button"
				aria-label="Open search"
				onClick={() => setMobileOpen(true)}
				className="ml-auto flex size-10 cursor-pointer items-center justify-center hover:text-accent lg:hidden"
			>
				<SearchIcon />
			</button>
			<form
				role="search"
				onSubmit={submit}
				className={
					mobileOpen
						? 'fixed inset-0 z-40 flex flex-col overflow-y-auto bg-page'
						: 'relative hidden w-full max-w-[34.375rem] lg:block'
				}
			>
				<div
					className={`flex h-[3.5625rem] items-center gap-1 focus-within:bg-card focus-within:outline-2 focus-within:outline-accent ${mobileOpen ? 'border-b border-line px-2' : 'border border-fg pl-3 pr-2'}`}
				>
					{mobileOpen ? (
						<button type="button" aria-label="Close search" onClick={() => setMobileOpen(false)} className={iconButton}>
							<BackIcon />
						</button>
					) : (
						<SearchIcon />
					)}
					<label htmlFor={`${listId}-input`} className="sr-only">
						Search games and products
					</label>
					<input
						ref={inputRef}
						id={`${listId}-input`}
						type="text"
						role="combobox"
						aria-expanded={expanded}
						aria-controls={expanded ? listId : undefined}
						aria-activedescendant={expanded && activeIndex >= 0 ? optionId(listId, activeIndex) : undefined}
						aria-autocomplete="list"
						autoComplete="off"
						placeholder="Search for games, top-ups and more"
						value={text}
						onChange={(event) => {
							setText(event.target.value);
							setListOpen(true);
							setActiveIndex(-1);
						}}
						onFocus={() => trimmed === '' && setListOpen(true)}
						onBlur={closeAll}
						onKeyDown={onKeyDown}
						className="h-full min-w-0 flex-1 bg-transparent px-2 text-lg font-extrabold text-fg outline-none placeholder:text-fg-muted"
					/>
					{text && (
						<button
							type="button"
							aria-label="Clear search"
							onClick={() => {
								setText('');
								setListOpen(true);
								inputRef.current?.focus();
							}}
							className={iconButton}
						>
							<CloseIcon size={20} />
						</button>
					)}
				</div>
				{expanded && (
					<div className={mobileOpen ? '' : 'absolute inset-x-0 top-full z-30 bg-page shadow-panel'}>
						{showProducts ? (
							<ProductSuggestions id={listId} items={products} activeIndex={activeIndex} onPick={openProduct} />
						) : (
							<RecentSearches id={listId} items={recent} activeIndex={activeIndex} onPick={search} onRemove={remove} />
						)}
					</div>
				)}
			</form>
		</>
	);
}
