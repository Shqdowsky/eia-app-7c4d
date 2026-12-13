import { useEffect } from 'react';

// Clears a warning after a while. A new message starts the time again.
// clear must keep its identity between renders (a state setter, a mutation's reset), or the time never runs out.
export function useAutoDismiss(message: unknown, clear: () => void) {
	useEffect(() => {
		if (!message) return;
		const timer = setTimeout(clear, 2000);
		return () => clearTimeout(timer);
	}, [message, clear]);
}
