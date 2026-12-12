import { useEffect, useId, useRef, useState, type SyntheticEvent } from 'react';
import { Link, useLocation } from 'react-router';
import { useLoginMutation, useRegisterMutation } from '../../api/api';

const COPY = {
	login: { title: 'Log in', question: 'New user?', other: 'Create one', to: '/register', button: 'Log in', password: 'current-password' },
	register: { title: 'Create account', question: 'Already have an account?', other: 'Log in', to: '/login', button: 'Create account', password: 'new-password' },
};

const API_MESSAGES: Record<string, string> = {
	invalid_credentials: 'Wrong email or password.',
	email_taken: 'This email already has an account.',
	too_many_requests: 'Too many attempts. Wait a minute and try again.',
};

const FIELD = 'h-[3.5rem] w-full bg-surface-deep px-4 text-base font-semibold shadow-field placeholder:text-fg-muted lg:text-sm';

type Field = 'email' | 'password';

// The same rules as the API: a bare address, and a password of 8 to 72 bytes.
function check(email: string, password: string): { field: Field; text: string } | undefined {
	if (email.length > 254 || !/^[^\s@<>()",;:]+@[^\s@<>()",;:]+$/.test(email)) {
		return { field: 'email', text: 'Enter a valid email address.' };
	}
	const bytes = new TextEncoder().encode(password).length;
	if (bytes < 8 || bytes > 72) return { field: 'password', text: 'The password must be 8 to 72 characters long.' };
}

export default function AuthForm({ mode }: { mode: 'login' | 'register' }) {
	const copy = COPY[mode];
	const id = useId();
	const { search } = useLocation();
	const emailRef = useRef<HTMLInputElement>(null);
	const passwordRef = useRef<HTMLInputElement>(null);
	const [email, setEmail] = useState('');
	const [password, setPassword] = useState('');
	const [invalid, setInvalid] = useState<ReturnType<typeof check>>();
	const [login, loginState] = useLoginMutation();
	const [register, registerState] = useRegisterMutation();
	const { error, isLoading, reset } = mode === 'login' ? loginState : registerState;

	// Seconds until the API's rate limit lets this visitor try again.
	const retryAfter = error && 'retryAfter' in error && 'status' in error && error.status === 429 ? Number(error.retryAfter) : 0;

	// Clearing the error re-enables the button.
	useEffect(() => {
		if (!retryAfter) return;
		const timer = setTimeout(reset, retryAfter * 1000);
		return () => clearTimeout(timer);
	}, [retryAfter, reset]);

	const code = error && 'data' in error ? (error.data as { error?: { code?: string } } | undefined)?.error?.code : undefined;
	const message = invalid?.text ?? (error ? (API_MESSAGES[code ?? ''] ?? 'Something went wrong. Please try again.') : undefined);

	function submit(event: SyntheticEvent) {
		event.preventDefault();
		reset();
		const problem = check(email.trim(), password);
		setInvalid(problem);
		if (problem) return (problem.field === 'email' ? emailRef : passwordRef).current?.focus();
		void (mode === 'login' ? login : register)({ email: email.trim(), password });
	}

	const errorProps = (field: Field) =>
		invalid?.field === field ? { 'aria-invalid': true, 'aria-describedby': `${id}-error` } : {};

	return (
		<div className="w-full bg-page px-5 py-6 lg:px-8">
			<h1 className="text-[1.3125rem] font-extrabold tracking-wide">{copy.title}</h1>
			<p className="mb-6 text-sm font-bold text-fg-secondary">
				{copy.question}{' '}
				<Link to={{ pathname: copy.to, search }} className="text-accent hover:underline">
					{copy.other}
				</Link>
			</p>
			<form noValidate onSubmit={submit} className="flex flex-col gap-3">
				<label htmlFor={`${id}-email`} className="sr-only">
					Email
				</label>
				<input
					ref={emailRef}
					id={`${id}-email`}
					type="email"
					name="email"
					autoComplete="email"
					placeholder="Email"
					value={email}
					onChange={(event) => setEmail(event.target.value)}
					className={FIELD}
					{...errorProps('email')}
				/>
				<label htmlFor={`${id}-password`} className="sr-only">
					Password
				</label>
				<input
					ref={passwordRef}
					id={`${id}-password`}
					type="password"
					name="password"
					autoComplete={copy.password}
					placeholder="Password"
					value={password}
					onChange={(event) => setPassword(event.target.value)}
					className={FIELD}
					{...errorProps('password')}
				/>
				{message && (
					<p id={`${id}-error`} role="alert" className="bg-danger px-3 py-2 text-sm font-semibold">
						{message}
					</p>
				)}
				<button
					type="submit"
					disabled={isLoading || retryAfter > 0}
					className="h-[2.25rem] cursor-pointer bg-accent text-[0.9375rem] font-extrabold text-on-accent disabled:cursor-not-allowed disabled:opacity-60"
				>
					{copy.button}
				</button>
			</form>
			<p className="mt-4 text-xs font-semibold text-fg-secondary">Demo site, not the real Eneba. Do not use a real password.</p>
		</div>
	);
}
