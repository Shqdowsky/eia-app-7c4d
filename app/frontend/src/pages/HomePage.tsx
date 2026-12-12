import { useGetBestSellersQuery, useGetPopularQuery } from '../api/api';
import { BannerStrip, CategorySlider, GenreSquares, ProductSlider } from '../features/home';

export default function HomePage() {
	const recommended = useGetBestSellersQuery({ limit: 5 });
	const popularGames = useGetPopularQuery({ product_type: 'Game', limit: 15 });
	const bestSellingEgiftCards = useGetBestSellersQuery({ product_type: 'eGift Cards', limit: 15 });
	const bestSellingGiftCards = useGetBestSellersQuery({ product_type: 'Gaming eCards', limit: 15 });

	return (
		<div className="-my-8 flex flex-col">
			{/* Every block below has its own h2, so this is the page's one h1. */}
			<h1 className="sr-only">Home</h1>
			{/* Edge to edge, outside the page column. */}
			<div className="mx-[calc(50%-50vw)]">
				<BannerStrip />
			</div>
			<div className="pt-10 pb-4">
				<CategorySlider />
			</div>
			<ProductSlider heading="Recommended for you" query={recommended} to="/store" linkLabel="See all" />
			<ProductSlider heading="Top games by popularity" query={popularGames} to="/store?product_type=Game" band />
			<ProductSlider heading="Best selling eGift Cards" query={bestSellingEgiftCards} to="/store?product_type=eGift%20Cards" />
			<ProductSlider heading="Best selling gift cards" query={bestSellingGiftCards} to="/store?product_type=Gaming%20eCards" band />
			<GenreSquares />
		</div>
	);
}
