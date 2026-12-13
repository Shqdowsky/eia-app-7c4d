import { Link } from 'react-router';
import logo from '../../assets/eneba-logo.svg';
import { AccountMenu } from '../../features/auth';
import { CartButton } from '../../features/cart';
import { CategoriesMenu } from '../../features/categories';
import { SearchBar } from '../../features/search';

export default function Header() {
	return (
		<header className="relative border-b border-line">
			<div className="mx-auto flex h-(--header-height) max-w-page items-center gap-4 px-4">
				<Link to="/">
					<img src={logo} alt="Eneba" width={222} height={69} className="h-6 w-auto lg:h-10" />
				</Link>
				<div className="flex min-w-0 flex-1 items-center justify-end gap-2 lg:justify-between lg:gap-4">
					<SearchBar />
					<div className="flex items-center gap-1 lg:ml-auto lg:gap-3">
						<CartButton />
						<AccountMenu />
					</div>
				</div>
			</div>
			<nav aria-label="Main" className="bg-black/25">
				<div className="mx-auto flex h-10 max-w-page items-center gap-6 px-4">
					<CategoriesMenu />
				</div>
			</nav>
		</header>
	);
}
