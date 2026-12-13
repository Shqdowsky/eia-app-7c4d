import { Link } from 'react-router';
import { METHOD_NAMES, type Order } from '../../../api/orders';
import { formatPrice, ProductCover } from '../../../shared';
import { formatDate } from '../utils/formatDate';

const FULFILLED = 'font-extrabold text-[#08795a] uppercase';
const TITLE = 'text-sm font-extrabold uppercase';

export default function OrderDetails({ order }: { order: Order }) {
	const price = (cents: number) => formatPrice(cents, order.currency);

	return (
		<div className="flex flex-col gap-3">
			<section aria-labelledby="products-title">
				<div className="grid grid-cols-2 bg-[#e7e7f5] px-5 py-3 lg:grid-cols-[2fr_1fr_2fr]">
					<h2 id="products-title" className={TITLE}>
						Ordered products
					</h2>
					<p className={`${TITLE} text-right lg:text-left`}>Delivery status</p>
				</div>
				<ul>
					{order.items.map((item, index) => (
						<li key={index} className="grid items-center gap-4 border-b border-[#e7e7f5] bg-white p-5 lg:grid-cols-[2fr_1fr_2fr]">
							<div className="flex gap-4">
								<div className="aspect-[2/3] w-16 shrink-0 self-start">
									<ProductCover name={item.name} coverUrl={item.cover_url} className="size-full text-fg" />
								</div>
								<div className="min-w-0 text-sm">
									<p className="text-base font-bold break-words">{item.name}</p>
									<p>
										{price(item.price_cents)} <span className="text-[#645c80]">× {item.quantity}</span>
									</p>
									<p>
										<span className="text-[#645c80]">Vendor:</span> {item.seller_name}
									</p>
								</div>
							</div>
							<p className={FULFILLED}>
								<span aria-hidden="true">✓ </span>
								Order fulfilled
							</p>
							<Link
								to={`/orders/${order.id}/keys`}
								aria-label={`View key for ${item.name}`}
								className="flex h-10 items-center justify-center bg-accent font-extrabold text-on-accent lg:w-full lg:max-w-md lg:justify-self-end"
							>
								View key
							</Link>
						</li>
					))}
				</ul>
			</section>
			<section aria-labelledby="payment-title" className="bg-white p-5">
				<h2 id="payment-title" className={TITLE}>
					Payment details
				</h2>
				<p className={`mt-3 text-2xl ${FULFILLED}`}>Payment complete</p>
				<p className="mt-4 text-sm">
					<span className="text-[#645c80]">Payment method:</span> {METHOD_NAMES[order.method]}
				</p>
				<p className="text-sm">
					<span className="text-[#645c80]">Payment date:</span> {formatDate(order.created_at)}
				</p>
			</section>
			<section aria-labelledby="summary-title" className="bg-white p-5">
				<h2 id="summary-title" className={TITLE}>
					Order summary
				</h2>
				<p className="mt-5 flex justify-between gap-2 text-lg font-extrabold">
					Total amount:
					<span>{price(order.total_cents)}</span>
				</p>
			</section>
		</div>
	);
}
