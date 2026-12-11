import { useState } from 'react';

const KEY = 'eneba.recentSearches';
const MAX = 5;

function load(): string[] {
	try {
		const saved: unknown = JSON.parse(localStorage.getItem(KEY) ?? '[]');
		return Array.isArray(saved) ? saved.filter((item) => typeof item === 'string').slice(0, MAX) : [];
	} catch {
		return [];
	}
}

// Client-only UI state, so it lives in localStorage and not on the server.
export function useRecentSearches() {
	const [recent, setRecent] = useState(load);

	function save(next: string[]) {
		setRecent(next);
		localStorage.setItem(KEY, JSON.stringify(next));
	}

	return {
		recent,
		add: (term: string) => save([term, ...recent.filter((item) => item !== term)].slice(0, MAX)),
		remove: (term: string) => save(recent.filter((item) => item !== term)),
	};
}
