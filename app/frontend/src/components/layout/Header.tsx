import { Link } from 'react-router';
import logo from '../../assets/eneba-logo.svg';

export default function Header() {
	return (
		<header className="border-b border-line">
			<div className="mx-auto flex h-(--header-height) max-w-page items-center px-4">
				<Link to="/">
					<img src={logo} alt="Eneba" width={222} height={69} className="h-6 w-auto lg:h-10" />
				</Link>
			</div>
		</header>
	);
}
