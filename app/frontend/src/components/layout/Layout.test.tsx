import { act, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, expect, test, vi } from 'vitest';
import { renderRoute } from '../../test/render';

beforeEach(() => {
	vi.stubGlobal('fetch', vi.fn(() => new Promise<Response>(() => {})));
});

test('renders the landmarks and the wordmark', () => {
	renderRoute();
	expect(screen.getByRole('banner')).toBeInTheDocument();
	expect(screen.getByRole('main')).toBeInTheDocument();
	expect(screen.getByRole('contentinfo')).toBeInTheDocument();
	expect(screen.getByRole('link', { name: 'Eneba' })).toHaveAttribute('href', '/');
});

test('the skip link is the first tab stop and points at main', async () => {
	renderRoute();
	await userEvent.tab();
	const skip = screen.getByRole('link', { name: 'Skip to content' });
	expect(skip).toHaveFocus();
	expect(skip).toHaveAttribute('href', `#${screen.getByRole('main').id}`);
});

test('the header has no Store link (the Store stays reachable through Categories and the homepage category slider, D60)', () => {
	renderRoute();
	expect(screen.queryByRole('link', { name: 'Store' })).not.toBeInTheDocument();
});

test('an unknown path shows the 404 page, which links home', async () => {
	const { router } = renderRoute('/no/such/page');
	expect(screen.getByRole('heading', { name: 'Highscore! 404' })).toBeInTheDocument();
	await userEvent.click(screen.getByRole('link', { name: 'Continue browsing' }));
	expect(router.state.location.pathname).toBe('/');
});

test('a new page starts at the top, so a link from the bottom of the homepage does not open the store scrolled down', async () => {
	const scrollTo = vi.fn();
	vi.stubGlobal('scrollTo', scrollTo);
	const { router } = renderRoute('/');
	scrollTo.mockClear();

	await act(() => router.navigate('/store?genre=RPG'));

	expect(scrollTo).toHaveBeenCalledWith(0, 0);
});
