import { useEffect } from 'react';
import { useGetProductsQuery } from '../api/api';
import { FilterSidebar, Pagination, ProductGrid, SortSelect, useStoreParams } from '../features/store';

export default function StorePage() {
	const { params, update, clearFilters } = useStoreParams();
	const { data, currentData, isFetching, isError, refetch } = useGetProductsQuery(params);
	const pageCount = data ? Math.ceil(data.total / data.page_size) : 0;

	// currentData, not data: data may still hold the previous request's result.
	const lastPage =
		currentData && currentData.items.length === 0 && currentData.total > 0
			? Math.ceil(currentData.total / currentData.page_size)
			: undefined;

	useEffect(() => {
		if (lastPage !== undefined && lastPage < params.page) update({ page: lastPage }, { replace: true, flushSync: false });
	});

	function changePage(page: number) {
		update({ page });
		window.scrollTo(0, 0);
	}

	return (
		<>
			<h1 className="mb-6 text-2xl font-bold lg:text-4xl">Store</h1>
			<div className="grid items-start gap-4 lg:grid-cols-[13.75rem_1fr]">
				<FilterSidebar />
				<div className="min-w-0">
					<div className="mb-4 flex flex-wrap items-center justify-between gap-2">
						<p aria-live="polite" className="text-sm font-semibold">
							{data && !isError && `${data.total} ${data.total === 1 ? 'product' : 'products'}`}
						</p>
						<SortSelect value={params.sort} onChange={(sort) => update({ sort })} />
					</div>
					<ProductGrid
						data={data}
						isFetching={isFetching}
						isError={isError}
						onRetry={refetch}
						onClear={clearFilters}
					/>
					{!isError && <Pagination page={params.page} pageCount={pageCount} onChange={changePage} />}
				</div>
			</div>
		</>
	);
}
