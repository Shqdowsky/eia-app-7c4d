import { screen } from '@testing-library/react';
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

test('the header has no Store link, and the home page still links to the store', () => {
	renderRoute();
	expect(screen.queryByRole('link', { name: 'Store' })).not.toBeInTheDocument();
	expect(screen.getByRole('link', { name: 'Browse the store' })).toHaveAttribute('href', '/store');
});

test('an unknown path shows the 404 page, which links home', async () => {
	renderRoute('/no/such/page');
	expect(screen.getByRole('heading', { name: 'Highscore! 404' })).toBeInTheDocument();
	await userEvent.click(screen.getByRole('link', { name: 'Continue browsing' }));
	expect(screen.getByRole('heading', { name: 'Digital game keys' })).toBeInTheDocument();
});
