import { useEffect } from 'react';
import { useGetProductsQuery } from '../api/api';
import { ActiveFilters, FilterSidebar, NoMatch, SortSelect, useStoreParams } from '../features/store';
import { Pagination, ProductGrid } from '../shared';

export default function StorePage() {
	const { params, update, clearFilters, activeFilters } = useStoreParams();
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

	const noMatch = !!params.q && !isFetching && !isError && data?.total === 0;
	// Nothing to filter when the text alone matches nothing; with filters set they stay, so they can be removed.
	const textOnly = noMatch && activeFilters === 0;

	return (
		<>
			<h1 className="mb-6 text-2xl font-bold lg:text-4xl">Store</h1>
			<div className={`grid items-start gap-4 ${textOnly ? '' : 'lg:grid-cols-[13.75rem_1fr]'}`}>
				{!textOnly && <FilterSidebar />}
				<div className="min-w-0">
					<ActiveFilters />
					{!textOnly && (
						<div className="mb-4 flex flex-wrap items-center justify-between gap-2">
							<p aria-live="polite" className="text-sm font-semibold">
								{data && !isError && `${data.total} ${data.total === 1 ? 'product' : 'products'}`}
							</p>
							<SortSelect value={params.sort} hasQuery={!!params.q} onChange={(sort) => update({ sort })} />
						</div>
					)}
					<ProductGrid
						data={data}
						isFetching={isFetching}
						isError={isError}
						onRetry={refetch}
						onClear={clearFilters}
						empty={params.q ? <NoMatch q={params.q} /> : undefined}
					/>
					{!isError && <Pagination page={params.page} pageCount={pageCount} onChange={changePage} />}
				</div>
			</div>
		</>
	);
}
