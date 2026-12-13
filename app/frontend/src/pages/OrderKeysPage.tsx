import { Link, useParams } from 'react-router';
import { useGetOrderQuery } from '../api/api';
import { KeyCard, OrderState } from '../features/orders';

export default function OrderKeysPage() {
	const { id = '' } = useParams();
	const { currentData: order, error, refetch } = useGetOrderQuery(id);

	return (
		<div className="mx-auto max-w-5xl">
			<h1 className="mb-8 text-center text-3xl font-extrabold">Get your product</h1>
			{!order ? (
				<OrderState error={error} onRetry={() => void refetch()} />
			) : (
				<>
					<ul className="flex flex-col gap-4">
						{order.items.map((item, index) => (
							<KeyCard key={index} item={item} />
						))}
					</ul>
					<div className="mt-4 flex flex-wrap items-center justify-between gap-3 bg-surface-deep p-4">
						<p>You can always find the code in My orders.</p>
						<Link to="/orders" className="border border-fg px-4 py-2 font-extrabold hover:bg-fg/10">
							My orders
						</Link>
					</div>
				</>
			)}
		</div>
	);
}
