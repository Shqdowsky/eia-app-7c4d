import type { OrderItem } from '../../../api/orders';
import { ProductCover } from '../../../shared';
import CopyKey from './CopyKey';

export default function KeyCard({ item }: { item: OrderItem }) {
	const facts = [
		['Region', item.region],
		['Platform', item.platform],
		['Product type', 'Digital key'],
	].filter(([, value]) => value);

	return (
		<li className="flex flex-col gap-4 bg-surface-deep p-4 sm:flex-row lg:gap-8">
			<div className="aspect-[2/3] w-16 shrink-0 self-start">
				<ProductCover name={item.name} coverUrl={item.cover_url} className="size-full" />
			</div>
			<div className="min-w-0 flex-1">
				<h2 className="font-extrabold break-words">{item.name}</h2>
				<dl className="my-4 flex flex-wrap gap-x-12 gap-y-3">
					{facts.map(([label, value]) => (
						<div key={label}>
							<dt className="text-xs text-fg-muted">{label}</dt>
							<dd className="text-lg font-extrabold uppercase">{value}</dd>
						</div>
					))}
				</dl>
				<p className="mb-2 text-fg-muted">Digital product key:</p>
				<ul className="flex flex-col gap-3 bg-card px-3 py-6">
					{item.keys.map((key) => (
						<CopyKey key={key} value={key} />
					))}
				</ul>
			</div>
		</li>
	);
}
