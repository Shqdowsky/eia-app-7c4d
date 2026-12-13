import { useState } from 'react';
import { Link } from 'react-router';
import { useGetCartQuery } from '../api/cartApi';

const showModal = (dialog: HTMLDialogElement | null) => dialog?.showModal();

const BUTTON = 'flex h-7 sm:flex-1 cursor-pointer items-center justify-center px-2 text-[0.9375rem] font-extrabold';

// Shown after "Add to cart". A modal <dialog> brings the focus trap, and Esc with it.
export default function CartAddedDialog({ onClose }: { onClose: () => void }) {
	const count = useGetCartQuery().data?.count ?? 0;
	const [opener] = useState(() => document.activeElement as HTMLElement | null);
	const close = (element: Element) => element.closest('dialog')!.close();

	return (
		<dialog
			ref={showModal}
			aria-labelledby="cart-added-title"
			aria-describedby="cart-added-count"
			onClose={() => {
				opener?.focus();
				onClose();
			}}
			// Only a click on the backdrop has the dialog itself as its target.
			onClick={(event) => event.target === event.currentTarget && event.currentTarget.close()}
			className="m-auto w-[31.25rem] max-w-[calc(100%-1.25rem)] bg-page text-center text-fg shadow-panel backdrop:bg-black/50"
		>
			<div className="px-2 py-8 sm:px-8">
				<svg aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" className="mx-auto size-[5.25rem]">
					<path d="M2 3h3l3 13h10l2.5-9" />
					<circle cx="9.5" cy="20" r="1.5" />
					<circle cx="16.5" cy="20" r="1.5" />
					<path d="m10.5 8.5 2.5 2.5 5-5.5" className="stroke-region" />
				</svg>
				<h2 id="cart-added-title" className="mt-4 text-xl font-extrabold">
					Added to cart
				</h2>
				<p id="cart-added-count" className="mt-1 text-sm text-fg-muted">
					You have{' '}
					<strong className="text-fg">
						{count} {count === 1 ? 'item' : 'items'}
					</strong>{' '}
					in your cart
				</p>
				<div className="mt-6 flex flex-col gap-3 sm:flex-row">
					<button type="button" onClick={(event) => close(event.currentTarget)} className={`${BUTTON} bg-accent text-on-accent`}>
						Continue shopping
					</button>
					<Link to="/checkout" onClick={(event) => close(event.currentTarget)} className={`${BUTTON} border border-fg hover:bg-fg/10`}>
						View cart
					</Link>
				</div>
			</div>
		</dialog>
	);
}
