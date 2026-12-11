import { Link, useParams } from 'react-router';
import { isNotFound, useGetProductQuery } from '../api/api';
import { BestOffer, OfferList, ProductDetails } from '../features/product';

export default function ProductPage() {
	// The route only renders this page when :slug is present.
	const { slug } = useParams();
	const { data, error, isLoading, refetch } = useGetProductQuery(slug!);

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
					<BestOffer offers={data.offers} />
				</aside>
			</div>
			<section id="offers" aria-label="All offers" className="mt-8">
				<OfferList offers={data.offers} />
			</section>
		</div>
	);
}
