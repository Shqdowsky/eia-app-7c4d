import { useGetHealthQuery } from '../../api/api';

export default function HealthStatus() {
	const { data, isError } = useGetHealthQuery();
	const status = isError ? 'unavailable' : data ? 'ok' : 'checking…';

	return <p role="status">API: {status}</p>;
}
