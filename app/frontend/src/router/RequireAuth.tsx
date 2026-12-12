import { Navigate, Outlet, useLocation } from 'react-router';
import { useUser } from '../features/auth';

export default function RequireAuth() {
	const { user, isLoading, failed, refetch } = useUser();
	const { pathname, search } = useLocation();

	if (user) return <Outlet />;
	if (isLoading) return <p role="status">Loading…</p>;
	if (failed) {
		return (
			<div role="alert">
				<p className="mb-4">Could not check your sign-in.</p>
				<button type="button" onClick={() => void refetch()} className="cursor-pointer border border-fg px-4 py-2 font-extrabold">
					Try again
				</button>
			</div>
		);
	}
	return <Navigate to={`/login?${new URLSearchParams({ ref: pathname + search })}`} replace />;
}
