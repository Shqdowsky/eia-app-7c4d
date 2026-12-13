import { Link } from 'react-router';
import logo from '../../../assets/eneba-logo.svg';

// The third step is only reached by paying, so it has no link.
const STEPS = [{ label: 'Cart', to: '/checkout' }, { label: 'Payment', to: '/payment' }, { label: 'Get your product' }];

export default function CheckoutHeader({ step }: { step: 1 | 2 | 3 }) {
	return (
		<header className="bg-surface-deep">
			<div className="mx-auto flex max-w-page flex-col items-center gap-3 px-4 py-4 lg:flex-row lg:gap-10">
				<Link to="/">
					<img src={logo} alt="Eneba" width={222} height={69} className="h-8 w-auto lg:h-12" />
				</Link>
				<ol aria-label="Checkout steps" className="flex w-full items-start text-xs font-semibold lg:flex-1 lg:items-center lg:text-sm">
					{STEPS.map(({ label, to }, index) => {
						const number = index + 1;
						const done = number < step;
						const current = number === step;
						const content = (
							<>
								<span
									aria-hidden="true"
									className={`flex size-6 shrink-0 items-center justify-center rounded-pill font-extrabold ${
										current ? 'bg-region text-on-accent' : done ? 'border-2 border-region text-region' : 'bg-fg/15 text-fg-muted'
									}`}
								>
									{done ? '✓' : number}
								</span>
								<span className={current ? 'text-region' : done ? 'text-fg' : 'text-fg-muted'}>
									{label}
									{done && <span className="sr-only"> (done)</span>}
								</span>
							</>
						);
						const layout = 'flex flex-col items-center gap-1 text-center lg:flex-row lg:gap-3';
						return (
							<li
								key={label}
								aria-current={current ? 'step' : undefined}
								className={`flex items-center ${index ? 'flex-1' : ''}`}
							>
								{index > 0 && <span aria-hidden="true" className="mx-2 h-px flex-1 bg-fg-muted/50" />}
								{/* After paying there is nothing to go back to. */}
								{to && !current && step < 3 ? (
									<Link to={to} className={`${layout} hover:underline`}>
										{content}
									</Link>
								) : (
									<span className={layout}>{content}</span>
								)}
							</li>
						);
					})}
				</ol>
			</div>
		</header>
	);
}
