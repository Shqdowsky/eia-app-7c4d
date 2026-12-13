import { useState, type MouseEvent } from 'react';
import { Link } from 'react-router';
import { useGetHomeBannersQuery } from '../../api/api';
import HomeBlock from './HomeBlock';

const imageClass = 'absolute inset-0 bg-cover bg-center transition-opacity duration-250 motion-reduce:transition-none';

export default function BannerStrip() {
	const query = useGetHomeBannersQuery();
	const [openId, setOpenId] = useState<number>();

	return (
		<HomeBlock query={query} heightClass="h-[12.25rem] lg:h-[16rem]" isEmpty={(data) => data.items.length === 0}>
			{({ items }) => {
				const open = items.find((banner) => banner.id === openId) ?? items[0];

				function handleClick(event: MouseEvent, id: number) {
					// Below lg every banner is an equal tile, so one tap follows the link.
					const tiles = window.matchMedia?.('(min-width: 64rem)').matches === false;
					if (tiles || id === open.id) return;
					event.preventDefault();
					setOpenId(id);
				}

				return (
					<ul className="flex h-[12.25rem] lg:h-[16rem]">
						{items.map((banner) => {
							const isOpen = banner.id === open.id;
							return (
								<li
									key={banner.id}
									className={`relative min-w-0 flex-1 basis-0 overflow-hidden transition-[flex-grow] duration-250 ease-in-out motion-reduce:transition-none ${isOpen ? 'lg:grow-[7]' : ''}`}
								>
									<Link
										to="/store"
										aria-label={banner.title}
										aria-current={isOpen ? 'true' : undefined}
										onClick={(event) => handleClick(event, banner.id)}
										onKeyDown={(event) => {
											if (event.key !== ' ') return;
											event.preventDefault();
											event.currentTarget.click();
										}}
										className="absolute inset-0 focus-visible:-outline-offset-4"
									>
										<div className={`${imageClass} ${isOpen ? 'lg:opacity-0' : ''}`} style={{ backgroundImage: `url("${banner.thumb_url}")` }} />
										<div className={`${imageClass} opacity-0 ${isOpen ? 'lg:opacity-100' : ''}`} style={{ backgroundImage: `url("${banner.image_url}")` }} />
									</Link>
								</li>
							);
						})}
					</ul>
				);
			}}
		</HomeBlock>
	);
}
