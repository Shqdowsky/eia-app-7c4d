import type { ReactNode } from 'react';

// D87: every homepage block fetches its own data and has its own loading,
// error and empty states, so one failing block never affects the others.
// This is the one bit of that behaviour every block needs, factored out so
// each block only has to describe its own content.
interface QueryState<T> {
	data?: T;
	isError: boolean;
	refetch: () => void;
}

interface Props<T> {
	query: QueryState<T>;
	heightClass: string;
	isEmpty: (data: T) => boolean;
	children: (data: T) => ReactNode;
}

export default function HomeBlock<T>({ query, heightClass, isEmpty, children }: Props<T>) {
	const { data, isError, refetch } = query;

	if (!data && isError) {
		return (
			<div role="alert" className="bg-card p-6">
				<p>Could not load this block.</p>
				<button
					type="button"
					onClick={refetch}
					className="mt-4 h-7 cursor-pointer bg-accent px-6 text-sm font-extrabold text-on-accent"
				>
					Try again
				</button>
			</div>
		);
	}

	if (!data) {
		return <div aria-hidden="true" className={`animate-pulse bg-card ${heightClass} motion-reduce:animate-none`} />;
	}

	if (isEmpty(data)) return null;

	return <>{children(data)}</>;
}
