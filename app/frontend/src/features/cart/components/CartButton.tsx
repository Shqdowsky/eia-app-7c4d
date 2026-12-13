import { useEffect, useState } from 'react';
import { useDispatch, useSelector } from 'react-redux';
import { useGetCartQuery } from '../../../api/api';
import { closeCartPanel, openCartPanel, selectCartPanelOpen } from '../store/cartPanelSlice';
import CartPanel from './CartPanel';

// The header's cart icon; it also holds the dropdown, which other places open through the slice.
export default function CartButton() {
	const count = useGetCartQuery().data?.count ?? 0;
	const open = useSelector(selectCartPanelOpen);
	const dispatch = useDispatch();
	const [icon, setIcon] = useState<HTMLButtonElement | null>(null);

	// Leaving for a page without this header must not leave the panel open for later.
	useEffect(() => () => void dispatch(closeCartPanel()), [dispatch]);

	return (
		<>
			<button
				ref={setIcon}
				type="button"
				aria-label={count ? `Cart, ${count} ${count === 1 ? 'item' : 'items'}` : 'Cart'}
				aria-haspopup="dialog"
				onClick={() => dispatch(openCartPanel())}
				className="relative flex size-10 shrink-0 cursor-pointer items-center justify-center hover:text-accent"
			>
				<svg aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" className="size-[1.625rem]">
					<path d="M2 3h3l2.5 12.5h11L21 7H6" />
					<circle cx="9" cy="20" r="1.5" />
					<circle cx="17" cy="20" r="1.5" />
				</svg>
				{count > 0 && (
					<span className="absolute top-0 right-0 flex h-[1.125rem] min-w-[1.125rem] items-center justify-center rounded-pill bg-danger px-1 text-xs font-extrabold text-fg">
						{count}
					</span>
				)}
			</button>
			{open && <CartPanel anchor={icon} onClose={() => dispatch(closeCartPanel())} />}
		</>
	);
}
