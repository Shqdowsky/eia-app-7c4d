import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { expect, test, vi } from 'vitest';
import { banner, mockHome } from '../../test/mockApi';
import { renderWithRouter } from '../../test/render';
import BannerStrip from './BannerStrip';

const banners = [
	banner({ id: 1, title: 'First deal', link_url: '/store?platform=Steam' }),
	banner({ id: 2, title: 'Second deal', link_url: '/store?platform=Xbox' }),
	banner({ id: 3, title: 'Third deal', link_url: '/store?platform=PC' }),
];

async function renderStrip() {
	mockHome({ banners });
	renderWithRouter(<BannerStrip />);
	await screen.findByRole('link', { name: 'First deal' });
}

const names = () => within(screen.getByRole('list')).getAllByRole('link').map((link) => link.getAttribute('aria-label'));
const link = (name: string) => screen.getByRole('link', { name });

test('the first banner is open by default and every banner links to the unfiltered Store', async () => {
	await renderStrip();
	expect(link('First deal')).toHaveAttribute('aria-current', 'true');
	for (const name of names()) expect(link(name!)).toHaveAttribute('href', '/store');
	expect(link('Second deal')).not.toHaveAttribute('aria-current');
});

test('clicking a closed banner opens it where it is, without reordering', async () => {
	await renderStrip();

	await userEvent.click(link('Second deal'));

	expect(link('Second deal')).toHaveAttribute('aria-current', 'true');
	expect(link('First deal')).not.toHaveAttribute('aria-current');
	expect(names()).toEqual(['First deal', 'Second deal', 'Third deal']);
});

test.each(['{Enter}', ' '])('a closed banner opens with the keyboard (%s)', async (key) => {
	await renderStrip();

	link('Third deal').focus();
	await userEvent.keyboard(key);

	expect(link('Third deal')).toHaveAttribute('aria-current', 'true');
	expect(link('Third deal')).toHaveFocus();
});

test('on narrow screens a tap follows the link instead of expanding', async () => {
	vi.stubGlobal('matchMedia', () => ({ matches: false }));
	await renderStrip();

	await userEvent.click(link('Second deal'));

	expect(link('Second deal')).not.toHaveAttribute('aria-current');
});

test('each banner draws the API URLs, relative or absolute, as background images with no <img>', async () => {
	const absolute = 'http://localhost:8080/banners/banner-2.jpg';
	const thumb = 'http://localhost:8080/banners/banner-2-thumb.jpg';
	mockHome({ banners: [banners[0], banner({ id: 2, title: 'Second deal', image_url: absolute, thumb_url: thumb })] });
	const { container } = renderWithRouter(<BannerStrip />);
	await screen.findByRole('link', { name: 'First deal' });

	const backgrounds = (name: string) => [...link(name).children].map((child) => (child as HTMLElement).style.backgroundImage);
	expect(backgrounds('First deal')).toEqual([`url("${banners[0].thumb_url}")`, `url("${banners[0].image_url}")`]);
	expect(backgrounds('Second deal')).toEqual([`url("${thumb}")`, `url("${absolute}")`]);
	expect(container.querySelector('img')).toBeNull();
});
