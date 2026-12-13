export default function CartIcon({ className = '' }: { className?: string }) {
	return (
		<svg aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" className={className}>
			<path d="M2 3h3l2.5 12.5h11L21 7H6" />
			<circle cx="9" cy="20" r="1.5" />
			<circle cx="17" cy="20" r="1.5" />
		</svg>
	);
}
