import { renderHook } from '@testing-library/react';
import { afterEach, expect, test, vi } from 'vitest';
import { useAutoDismiss } from './useAutoDismiss';

afterEach(() => void vi.useRealTimers());

test('clears a message after 2 seconds, counting again for a new one', () => {
	vi.useFakeTimers();
	const clear = vi.fn();
	const { rerender } = renderHook(({ message }) => useAutoDismiss(message, clear), { initialProps: { message: '' } });
	vi.advanceTimersByTime(10_000);
	expect(clear).not.toHaveBeenCalled();

	rerender({ message: 'first' });
	vi.advanceTimersByTime(1500);
	rerender({ message: 'second' });
	vi.advanceTimersByTime(1999);
	expect(clear).not.toHaveBeenCalled();
	vi.advanceTimersByTime(1);
	expect(clear).toHaveBeenCalledOnce();
});
