import { render, screen } from '@testing-library/react';
import { expect, test, vi } from 'vitest';
import App from './App';

test('renders the app', () => {
	vi.stubGlobal('fetch', vi.fn(() => new Promise<Response>(() => {})));
	render(<App />);
	expect(screen.getByRole('heading', { level: 1 })).toBeInTheDocument();
});
