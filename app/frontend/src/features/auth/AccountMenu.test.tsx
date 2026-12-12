import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { expect, test, vi } from 'vitest';
import { mockAuth, user } from '../../test/mockApi';
import { renderRoute } from '../../test/render';

const account = { name: `Account: ${user.email}` };

test('signed out: Log in and Register carry the current page in ref', async () => {
	mockAuth();
	renderRoute('/store?genre=RPG');
	const ref = '?ref=%2Fstore%3Fgenre%3DRPG';
	expect(await screen.findByRole('link', { name: 'Log in' })).toHaveAttribute('href', `/login${ref}`);
	expect(screen.getByRole('link', { name: 'Register' })).toHaveAttribute('href', `/register${ref}`);
});

test('signed out on mobile: the account icon opens Log in and Register', async () => {
	mockAuth();
	renderRoute('/');
	await userEvent.click(await screen.findByRole('button', { name: 'Account' }));
	// The desktop pair plus the panel's pair; CSS shows one of them.
	expect(screen.getAllByRole('link', { name: 'Log in' })).toHaveLength(2);
	expect(screen.getAllByRole('link', { name: 'Register' })).toHaveLength(2);
	await userEvent.keyboard('{Escape}');
	expect(screen.getAllByRole('link', { name: 'Log in' })).toHaveLength(1);
});

test('shows nothing in the account spot while getMe is loading', () => {
	vi.stubGlobal('fetch', () => new Promise<Response>(() => {}));
	renderRoute('/');
	expect(screen.queryByRole('link', { name: 'Log in' })).not.toBeInTheDocument();
	expect(screen.queryByRole('button', { name: /Account/ })).not.toBeInTheDocument();
});

test('signed in: the menu closes with Escape and an outside click', async () => {
	mockAuth({ signedIn: true });
	renderRoute('/');
	const button = await screen.findByRole('button', account);

	await userEvent.click(button);
	expect(screen.getByRole('link', { name: 'My orders' })).toHaveAttribute('href', '/orders');
	await userEvent.keyboard('{Escape}');
	expect(screen.queryByRole('link', { name: 'My orders' })).not.toBeInTheDocument();
	expect(button).toHaveFocus();

	await userEvent.click(button);
	await userEvent.click(screen.getByRole('main'));
	expect(button).toHaveAttribute('aria-expanded', 'false');
});

test('Log out signs out', async () => {
	const posts = mockAuth({ signedIn: true });
	renderRoute('/');
	await userEvent.click(await screen.findByRole('button', account));
	await userEvent.click(screen.getByRole('button', { name: 'Log out' }));

	expect(await screen.findByRole('link', { name: 'Log in' })).toBeInTheDocument();
	expect(screen.queryByRole('button', account)).not.toBeInTheDocument();
	expect(posts.map((post) => post.path)).toEqual(['/api/auth/logout']);
});
