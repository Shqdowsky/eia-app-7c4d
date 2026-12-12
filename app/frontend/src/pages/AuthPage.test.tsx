import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { expect, test } from 'vitest';
import { mockAuth, user } from '../test/mockApi';
import { renderRoute } from '../test/render';

async function submit(button: string, email = user.email, password = 'long enough') {
	await userEvent.type(screen.getByLabelText('Email'), email);
	await userEvent.type(screen.getByLabelText('Password'), password);
	await userEvent.click(screen.getByRole('button', { name: button }));
}

test('log in posts the credentials and returns to ref; no site header', async () => {
	const posts = mockAuth();
	const { router } = renderRoute('/login?ref=%2Forders');
	expect(screen.queryByRole('navigation')).not.toBeInTheDocument();
	expect(screen.getByLabelText('Password')).toHaveAttribute('autocomplete', 'current-password');

	await submit('Log in', `  ${user.email} `);

	expect(await screen.findByRole('heading', { name: 'My orders' })).toBeInTheDocument();
	expect(router.state.location.pathname).toBe('/orders');
	expect(posts).toEqual([{ path: '/api/auth/login', body: { email: user.email, password: 'long enough' } }]);
});

test('the link to the other page keeps ref, and register returns to it', async () => {
	const posts = mockAuth();
	const { router } = renderRoute('/login?ref=%2Fcheckout');
	await userEvent.click(screen.getByRole('link', { name: 'Create one' }));
	expect(router.state.location.search).toBe('?ref=%2Fcheckout');
	expect(screen.getByLabelText('Password')).toHaveAttribute('autocomplete', 'new-password');

	await submit('Create account');

	expect(await screen.findByRole('heading', { name: 'Checkout' })).toBeInTheDocument();
	expect(posts[0].path).toBe('/api/auth/register');
});

test.each(['//evil.example', '/\\evil.example', 'https://evil.example', '/\t/evil.example'])(
	'ref %j is rejected and login goes home',
	async (ref) => {
		mockAuth();
		const { router } = renderRoute(`/login?${new URLSearchParams({ ref })}`);
		await submit('Log in');
		await expect.poll(() => router.state.location.pathname).toBe('/');
	},
);

test('a signed-in visitor is sent on at once', async () => {
	mockAuth({ signedIn: true });
	const { router } = renderRoute('/register?ref=%2Forders');
	await expect.poll(() => router.state.location.pathname).toBe('/orders');
});

test.each([
	['invalid_credentials', 401, 'Wrong email or password.'],
	['email_taken', 409, 'This email already has an account.'],
	['internal_error', 500, 'Something went wrong. Please try again.'],
])('announces %s', async (code, status, text) => {
	mockAuth({ failure: { status, code } });
	renderRoute('/login');
	await submit('Log in');
	expect(await screen.findByRole('alert')).toHaveTextContent(text);
	expect(screen.getByRole('button', { name: 'Log in' })).toBeEnabled();
});

test('a rate limit disables the button until Retry-After has passed', async () => {
	mockAuth({ failure: { status: 429, code: 'too_many_requests', retryAfter: 1 } });
	renderRoute('/login');
	await submit('Log in');
	const button = screen.getByRole('button', { name: 'Log in' });
	expect(await screen.findByRole('alert')).toHaveTextContent('Too many attempts. Wait a minute and try again.');
	expect(button).toBeDisabled();

	await waitFor(() => expect(button).toBeEnabled(), { timeout: 2000 });
	expect(screen.queryByRole('alert')).not.toBeInTheDocument();
});

test.each([
	['not-an-email', 'long enough', 'Email', 'Enter a valid email address.'],
	[user.email, 'short', 'Password', 'The password must be 8 to 72 characters long.'],
	// 37 characters but 74 bytes.
	[user.email, 'é'.repeat(37), 'Password', 'The password must be 8 to 72 characters long.'],
])('checks %s / %s before sending', async (email, password, field, text) => {
	const posts = mockAuth();
	renderRoute('/register');
	await submit('Create account', email, password);
	expect(screen.getByRole('alert')).toHaveTextContent(text);
	expect(screen.getByLabelText(field)).toHaveFocus();
	expect(screen.getByLabelText(field)).toHaveAttribute('aria-invalid', 'true');
	expect(posts).toEqual([]);
});
