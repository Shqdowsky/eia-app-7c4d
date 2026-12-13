import { Link, Navigate, useSearchParams } from 'react-router';
import logo from '../assets/eneba-logo.svg';
import { AuthForm, useUser } from '../features/auth';

// Only a path on this site: "//host" and "/\host" lead elsewhere, and browsers drop tabs and newlines.
function sitePath(ref: string | null) {
	return ref && /^\/(?![/\\])[^\t\r\n]*$/.test(ref) ? ref : '/';
}

export default function AuthPage({ mode }: { mode: 'login' | 'register' }) {
	const [searchParams] = useSearchParams();
	const { user } = useUser();

	// Covers both a signed-in visitor and a successful submit.
	if (user) return <Navigate to={sitePath(searchParams.get('ref'))} replace />;

	return (
		<div className="flex min-h-dvh flex-col bg-page lg:bg-card">
			<header className="p-5">
				<Link to="/" className="inline-block">
					<img src={logo} alt="Eneba" width={222} height={69} className="h-[3.25rem] w-auto" />
				</Link>
			</header>
			<main className="flex-1 lg:grid lg:grid-cols-[minmax(0,37.5rem)_23.75rem] lg:content-center lg:items-center lg:justify-center lg:gap-10 lg:px-8 lg:pb-20">
				<p className="hidden text-[5.5rem] leading-none font-extrabold lg:block">Hi!
					<br />
					It's nice to see you!</p>
				<AuthForm mode={mode} />
			</main>
		</div>
	);
}
