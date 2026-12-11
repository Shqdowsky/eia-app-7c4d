export default function Chevron({ className = '' }: { className?: string }) {
	return (
		<svg aria-hidden="true" viewBox="0 0 13 10" className={`h-2 w-[0.8125rem] shrink-0 ${className}`}>
			<path d="M2 7 6.5 2.5 11 7" fill="none" stroke="currentColor" strokeWidth="2" />
		</svg>
	);
}
