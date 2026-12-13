import { useGetOrdersQuery } from '../api/api';
import { LightPage, OrderList } from '../features/orders';

export default function OrdersPage() {
	const { data, isError, refetch } = useGetOrdersQuery();

	return (
		<LightPage>
			<h1 className="mb-6 text-xl font-extrabold tracking-wide uppercase">Orders</h1>
			{data ? (
				<OrderList orders={data.items} />
			) : isError ? (
				<div role="alert">
					<p className="mb-4">Could not load your orders.</p>
					<button type="button" onClick={() => void refetch()} className="cursor-pointer border border-current px-4 py-2 font-extrabold">
						Try again
					</button>
				</div>
			) : (
				<p role="status">Loading your orders…</p>
			)}
		</LightPage>
	);
}
