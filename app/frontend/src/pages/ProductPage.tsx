import { useDispatch } from 'react-redux';
import { Link, useNavigate, useParams } from 'react-router';
import { isNotFound } from '../api/base';
import { cartErrorCode, cartErrorMessage, openCartAdded, useAddCartItemMutation } from '../features/cart';
import { useAutoDismiss, useGetProductQuery } from '../shared';
import { BestOffer, OfferList, ProductDetails } from '../features/product';

export default function ProductPage() {
	// The route only renders this page when :slug is present.
	const { slug } = useParams();
	const { data, error, isLoading, refetch } = useGetProductQuery(slug!);
	const [addItem, { isLoading: adding, error: addError, originalArgs: addedId, reset }] = useAddCartItemMutation();
	const dispatch = useDispatch();
	const navigate = useNavigate();
	useAutoDismiss(addError, reset);

	async function add(offerId: number, buyNow: boolean) {
		if (adding) return;
		const result = await addItem(offerId);
		// At the limit the item is already in the cart, so Buy now still goes there.
		if (buyNow && (!result.error || cartErrorCode(result.error) === 'quantity_limit')) navigate('/checkout');
		else if (!result.error) dispatch(openCartAdded());
	}

	const buyNow = (offerId: number) => void add(offerId, true);
	const addToCart = (offerId: number) => void add(offerId, false);

	if (isLoading) {
		return <div className="h-96 animate-pulse bg-card motion-reduce:animate-none" />;
	}

	if (error) {
		if (isNotFound(error)) {
			return (
				<div>
					<p className="mb-4 text-xl font-bold">Product not found</p>
					<Link to="/store" className="font-extrabold text-accent hover:underline">
						Back to the store
					</Link>
				</div>
			);
		}
		return (
			<div role="alert">
				<p className="mb-4">Product could not be loaded.</p>
				<button
					type="button"
					onClick={refetch}
					className="h-8 cursor-pointer bg-accent px-6 text-sm font-extrabold text-on-accent"
				>
					Try again
				</button>
			</div>
		);
	}

	if (!data) return null;

	return (
		<div>
			<div className="grid items-start gap-6 lg:grid-cols-[12.5rem_1fr_21.875rem]">
				<ProductDetails product={data} />
				<aside aria-label="Best offer">
					<BestOffer offers={data.offers} busy={adding} onBuyNow={buyNow} onAddToCart={addToCart} />
				</aside>
			</div>
			<section id="offers" aria-label="All offers" className="mt-8">
				<OfferList offers={data.offers} busy={adding} onBuyNow={buyNow} onAddToCart={addToCart} />
			</section>
			{/* Fixed, so it is seen from whichever button was pressed. Another product drops it. */}
			{addError && data.offers.some((offer) => offer.id === addedId) && (
				<p role="alert" className="fixed inset-x-4 bottom-4 z-20 mx-auto max-w-md bg-danger px-4 py-3 text-center font-bold shadow-panel">
					{cartErrorMessage(addError)}
				</p>
			)}
		</div>
	);
}
