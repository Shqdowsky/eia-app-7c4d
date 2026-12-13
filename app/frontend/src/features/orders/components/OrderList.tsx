import { useState } from 'react';
import { Link } from 'react-router';
import { METHOD_NAMES, type Order } from '../../../api/orders';
import { formatPrice } from '../../../shared';
import { formatDate } from '../utils/formatDate';

const COLUMNS = ['Date', 'Status', 'Order title', 'Order ID', 'Payment method', 'Total amount'];
// One table for both layouts: on mobile each row is a card and each cell names itself.
const CELL = 'max-lg:flex max-lg:justify-between max-lg:gap-4 max-lg:py-1 lg:px-4 lg:py-5';

export default function OrderList({ orders }: { orders: Order[] }) {
	const [search, setSearch] = useState('');
	// "#7" and "7" both work.
	const id = search.trim().replace(/^#/, '');
	const shown = orders.filter((order) => String(order.id).includes(id));

	if (orders.length === 0) {
		return (
			<div className="bg-white p-6">
				<p className="mb-3 font-bold">You have no orders yet.</p>
				<Link to="/store" className="font-semibold text-page underline">
					Browse the store
				</Link>
			</div>
		);
	}

	return (
		<>
			<div className="mb-6 flex flex-wrap items-center gap-x-6 gap-y-2">
				<input
					type="search"
					aria-label="Search by order ID"
					placeholder="Search by order ID"
					value={search}
					onChange={(event) => setSearch(event.target.value)}
					className="h-11 w-full max-w-xs border border-[#7a68b0] bg-white px-4 text-sm placeholder:text-[#645c80]"
				/>
				<button type="button" onClick={() => setSearch('')} className="cursor-pointer py-2 text-page hover:underline">
					Reset filters
				</button>
			</div>
			<p role="status" className={shown.length ? 'sr-only' : 'bg-white p-6 font-bold'}>
				{shown.length ? `${shown.length} ${shown.length === 1 ? 'order' : 'orders'} shown` : 'No order matches that ID.'}
			</p>
			{shown.length > 0 && (
				<table aria-label="Orders" className="w-full text-left text-sm max-lg:block">
					<thead className="bg-[#e7e7f5] text-xs uppercase max-lg:sr-only">
						<tr>
							{COLUMNS.map((column) => (
								<th key={column} scope="col" className="px-4 py-3 font-extrabold tracking-wide">
									{column}
								</th>
							))}
							<th scope="col">
								<span className="sr-only">Actions</span>
							</th>
						</tr>
					</thead>
					<tbody className="max-lg:flex max-lg:flex-col max-lg:gap-3">
						{shown.map((order) => {
							const more = order.items.length - 1;
							const cells = [
								formatDate(order.created_at),
								<span className="font-semibold text-[#08795a] uppercase">Order fulfilled</span>,
								`${order.items[0]?.name ?? ''}${more > 0 ? ` +${more} more` : ''}`,
								order.id,
								METHOD_NAMES[order.method],
								<span className="text-lg font-extrabold">{formatPrice(order.total_cents, order.currency)}</span>,
							];
							return (
								<tr key={order.id} className="bg-white max-lg:block max-lg:p-4 lg:border-t lg:border-[#e7e7f5]">
									{cells.map((cell, index) => (
										<td key={COLUMNS[index]} className={CELL}>
											<span className="shrink-0 font-bold lg:hidden">{COLUMNS[index]}</span>
											<span className="max-lg:text-right">{cell}</span>
										</td>
									))}
									<td className="max-lg:block max-lg:pt-2 lg:px-4 lg:text-right">
										<Link to={`/orders/${order.id}`} aria-label={`Details of order ${order.id}`} className="inline-block py-1 font-semibold text-page hover:underline">
											Details
										</Link>
									</td>
								</tr>
							);
						})}
					</tbody>
				</table>
			)}
		</>
	);
}
