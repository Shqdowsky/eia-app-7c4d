import { useEffect, useState } from 'react';
import { useDispatch, useSelector } from 'react-redux';
import { CartIcon } from '../../../shared';
import { useGetCartQuery } from '../api/cartApi';
import { closeCartAdded, closeCartPanel, openCartPanel, selectCartAdded, selectCartPanelOpen } from '../store/cartPanelSlice';
import CartAddedDialog from './CartAddedDialog';
import CartPanel from './CartPanel';

// The header's cart icon; it also holds the dropdown and the "Added to cart" pop-up, opened through the slice.
export default function CartButton() {
	const count = useGetCartQuery().data?.count ?? 0;
	const open = useSelector(selectCartPanelOpen);
	const added = useSelector(selectCartAdded);
	const dispatch = useDispatch();
	const [icon, setIcon] = useState<HTMLButtonElement | null>(null);

	// Leaving for a page without this header must not leave the panel open for later.
	useEffect(
		() => () => {
			dispatch(closeCartPanel());
			dispatch(closeCartAdded());
		},
		[dispatch],
	);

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
				<CartIcon className="size-[1.625rem]" />
				{count > 0 && (
					<span className="absolute top-0 right-0 flex h-[1.125rem] min-w-[1.125rem] items-center justify-center rounded-pill bg-danger px-1 text-xs font-extrabold text-fg">
						{count}
					</span>
				)}
			</button>
			{open && <CartPanel anchor={icon} onClose={() => dispatch(closeCartPanel())} />}
			{added && <CartAddedDialog onClose={() => dispatch(closeCartAdded())} />}
		</>
	);
}
