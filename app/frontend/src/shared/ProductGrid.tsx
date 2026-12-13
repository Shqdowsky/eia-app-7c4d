import type { ReactNode } from 'react';
import type { ProductList } from './api/catalogApi';
import ProductCard from './ProductCard';

const GRID = 'grid grid-cols-2 gap-2 md:grid-cols-3 md:gap-4 lg:grid-cols-4';

interface Props {
	data: ProductList | undefined;
	isFetching: boolean;
	isError: boolean;
	onRetry: () => void;
	onClear?: () => void;
	// Replaces the store's "No products match these filters" block (rendered as given).
	empty?: ReactNode;
}

const buttonClass = 'mt-4 h-7 cursor-pointer bg-accent px-6 text-sm font-extrabold text-on-accent';

export default function ProductGrid({ data, isFetching, isError, onRetry, onClear, empty }: Props) {
	if (isError && !isFetching) {
		return (
			<div role="alert" className="bg-card p-6">
				<p>Products could not be loaded.</p>
				<button type="button" onClick={onRetry} className={buttonClass}>
					Try again
				</button>
			</div>
		);
	}

	if (data && data.items.length === 0 && data.total === 0 && !isFetching) {
		if (empty) return <>{empty}</>;
		return (
			<div className="bg-card p-6">
				<p>No products match these filters</p>
				<button type="button" onClick={onClear} className={buttonClass}>
					Clear filters
				</button>
			</div>
		);
	}

	if (!data?.items.length) {
		return (
			<div className={GRID} role="status" aria-label="Loading products">
				{Array.from({ length: 8 }, (_, index) => (
					<div key={index} className="aspect-1/2 animate-pulse bg-card motion-reduce:animate-none" />
				))}
			</div>
		);
	}

	return (
		<ul className={`${GRID} ${isFetching ? 'opacity-60' : ''}`} aria-busy={isFetching}>
			{data.items.map((product) => (
				<li key={product.id}>
					<ProductCard product={product} />
				</li>
			))}
		</ul>
	);
}
