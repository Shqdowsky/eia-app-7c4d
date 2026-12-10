import { Link } from 'react-router';
import background from '../assets/not-found-background.png';
import ghosts from '../assets/not-found-ghosts.png';

export default function NotFoundPage() {
	return (
		<div className="mb-10 lg:mt-21 lg:mb-18">
			{/* Positioned against the Layout root, so it also sits behind the header. */}
			<img src={background} alt="" className="absolute inset-0 -z-10 size-full object-cover" />
			<h1 className="mb-7 text-[2.3rem] leading-[1.3] font-extrabold lg:text-[3.8125rem]">Highscore! 404</h1>
			<p className="mb-11 text-lg leading-[1.3] lg:text-[1.3125rem]">
				We're pretty sure something went horribly wrong
			</p>
			<Link
				to="/"
				className="inline-flex h-7 w-44 items-center justify-center border border-fg text-[0.9375rem] font-extrabold hover:bg-fg/10"
			>
				Continue browsing
			</Link>
			<img src={ghosts} alt="" width={1044} height={424} className="mx-auto mt-21 hidden h-auto lg:block" />
		</div>
	);
}
