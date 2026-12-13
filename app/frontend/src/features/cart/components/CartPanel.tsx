import { useEffect, useRef, useState } from 'react';
import { Link } from 'react-router';
import { useGetCartQuery } from '../../../api/api';
import { formatPrice } from '../../../shared';
import CartLines from './CartLines';
import CartStatus from './CartStatus';
import EmptyCart from './EmptyCart';

// Defined outside the component so React calls it only when the dialog appears.
// Without the focus call the browser starts on the heading, which has a tabindex.
function showModal(dialog: HTMLDialogElement | null) {
	dialog?.showModal();
	dialog?.querySelector('button')?.focus();
}

const ACTION = 'flex h-7 items-center justify-center text-[0.9375rem] font-extrabold';

// Puts the dropdown under the cart icon, its arrow pointing at it. On a scrolled page the icon
// is out of view, so the dropdown goes to the top without an arrow.
function place(anchor: HTMLElement | null) {
	const width = document.documentElement.clientWidth;
	const rect = anchor?.getBoundingClientRect();
	const center = rect ? rect.x + rect.width / 2 : width;
	const right = width < 640 ? 10 : Math.max(width - center - 32, 10);
	const inView = !!rect && rect.bottom > 0;
	return { top: inView ? rect.bottom + 10 : 10, right, arrow: inView ? width - right - center : null };
}

// A modal <dialog> brings the focus trap and Esc with it.
export default function CartPanel({ anchor, onClose }: { anchor: HTMLElement | null; onClose: () => void }) {
	const [{ top, right, arrow }, setPosition] = useState(() => place(anchor));
	// A resized or rotated window moves the icon.
	useEffect(() => {
		const update = () => setPosition(place(anchor));
		window.addEventListener('resize', update);
		return () => window.removeEventListener('resize', update);
	}, [anchor]);
	const { data, isError, refetch } = useGetCartQuery();
	const [opener] = useState(() => document.activeElement as HTMLElement | null);
	const heading = useRef<HTMLHeadingElement>(null);

	return (
		<dialog
			ref={showModal}
			aria-labelledby="cart-panel-title"
			onClose={() => {
				opener?.focus();
				onClose();
			}}
			// Only a click on the backdrop has the dialog itself as its target.
			onClick={(event) => event.target === event.currentTarget && event.currentTarget.close()}
			style={{ top, right }}
			className="fixed bottom-auto left-auto m-0 max-h-none w-[22.5rem] max-w-[calc(100%-1.25rem)] overflow-visible bg-surface text-fg shadow-panel backdrop:bg-black/50"
		>
			{arrow !== null && (
				<span aria-hidden="true" style={{ right: arrow }} className="absolute -top-1.5 size-3 translate-x-1/2 rotate-45 bg-surface" />
			)}
			<div className="relative flex flex-col" style={{ maxHeight: `calc(100dvh - ${top + 10}px)` }}>
				<div className="flex items-center justify-between gap-2 border-b border-fg/15 px-4 py-3">
					<h2 ref={heading} id="cart-panel-title" tabIndex={-1} className="text-xl font-extrabold">
						My shopping cart
					</h2>
					<button
						type="button"
						aria-label="Close cart"
						onClick={(event) => event.currentTarget.closest('dialog')!.close()}
						className="cursor-pointer px-2 text-3xl hover:text-accent"
					>
						×
					</button>
				</div>
				{!data ? (
					<div className="p-4">
						<CartStatus isError={isError} onRetry={() => void refetch()} />
					</div>
				) : data.items.length === 0 ? (
					<EmptyCart onLeave={onClose} />
				) : (
					<>
						<div className="min-h-0 overflow-y-auto p-4">
							<CartLines items={data.items} onRemoved={() => heading.current?.focus()} />
						</div>
						<div className="border-t border-fg/15 p-4">
							<p className="mb-3 flex items-center justify-between gap-2 font-extrabold">
								Total
								<span className="text-4xl">{formatPrice(data.total_cents, data.currency)}</span>
							</p>
							<Link to="/checkout" onClick={onClose} className={`${ACTION} mb-2 bg-accent text-on-accent`}>
								View cart
							</Link>
							<Link to="/payment" onClick={onClose} className={`${ACTION} border border-fg hover:bg-fg/10`}>
								Checkout now
							</Link>
						</div>
					</>
				)}
			</div>
		</dialog>
	);
}
