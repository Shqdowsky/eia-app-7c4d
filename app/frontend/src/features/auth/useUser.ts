import { useGetMeQuery } from '../../api/api';

export function useUser() {
	const { data, error, isLoading, refetch } = useGetMeQuery();
	const signedOut = !!error && 'status' in error && error.status === 401;
	// A later 401 (expired cookie) leaves the old data in the cache, so it is ignored.
	const user = signedOut ? undefined : data;
	// failed: we could not find out, which is not the same as signed out.
	return { user, isLoading: isLoading && !user, failed: !!error && !signedOut && !user, refetch };
}
