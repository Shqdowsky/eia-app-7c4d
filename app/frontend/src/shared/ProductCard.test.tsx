import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { expect, test, vi } from 'vitest';
import { CartButton } from '../features/cart';
import { cart, cartItem, offer, product, productDetail } from '../test/mockApi';
import { renderWithRouter } from '../test/render';
import ProductCard from './ProductCard';

function renderCard(overrides = {}) {
	return renderWithRouter(<ProductCard product={product(overrides)} />);
}

// Renders a card beside the header's cart icon and returns the added offer ids.
async function addFromCard(offers: ReturnType<typeof offer>[]) {
	const added: number[] = [];
	vi.stubGlobal('fetch', async (request: Request) => {
		const { pathname } = new URL(request.url);
		if (pathname === '/api/products/star-farm') return new Response(JSON.stringify(productDetail({ offers })));
		if (request.method === 'POST') added.push((await request.json()).offer_id);
		return new Response(JSON.stringify(cart(added.map((offer_id) => cartItem({ offer_id })))));
	});
	renderWithRouter(
		<>
			<CartButton />
			<ProductCard product={product()} />
		</>,
	);
	await userEvent.click(screen.getByRole('button', { name: 'Add to cart: Star Farm' }));
	return added;
}

test('"Add to cart" adds the cheapest offer in stock and opens the cart', async () => {
	const added = await addFromCard([
		offer({ id: 1, price_cents: 900 }),
		offer({ id: 2, price_cents: 500, stock_count: 0 }),
		offer({ id: 3, price_cents: 700 }),
	]);
	expect(await screen.findByRole('dialog', { name: 'My shopping cart' })).toBeInTheDocument();
	expect(added).toEqual([3]);
});

test('"Add to cart" says so when nothing is in stock', async () => {
	const added = await addFromCard([offer({ stock_count: 0 })]);
	expect(await screen.findByRole('alert')).toHaveTextContent('This item is out of stock.');
	expect(added).toEqual([]);
});

test('is one link to the product page, named after the product', () => {
	renderCard();
	const links = screen.getAllByRole('link');
	expect(links).toHaveLength(1);
	expect(links[0]).toHaveAttribute('href', '/products/star-farm');
	expect(links[0]).toHaveAccessibleName('Star Farm');
});

test('shows the name, badges, price, offer count and cover placeholder', () => {
	renderCard();
	expect(screen.getByRole('heading', { name: 'Star Farm' })).toBeInTheDocument();
	for (const text of ['Steam', 'Global', '€5.99', '4 offers', 'SF']) {
		expect(screen.getByText(text)).toBeInTheDocument();
	}
});

test('renders no empty badge', () => {
	const { container } = renderCard({ platform: '', region: '', offers_count: 1 });
	const empty = [...container.querySelectorAll('p')].filter((element) => !element.textContent);
	expect(empty).toHaveLength(0);
	expect(screen.getByText('1 offer')).toBeInTheDocument();
});
