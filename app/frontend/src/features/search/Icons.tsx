const base = { 'aria-hidden': true, fill: 'none', stroke: 'currentColor', strokeWidth: 2, strokeLinecap: 'round' as const };

export const SearchIcon = ({ size = 24 }: { size?: number }) => (
	<svg {...base} width={size} height={size} viewBox="0 0 24 24">
		<circle cx="10.5" cy="10.5" r="7" />
		<path d="m16 16 5 5" />
	</svg>
);

export const ClockIcon = ({ size = 16 }: { size?: number }) => (
	<svg {...base} width={size} height={size} viewBox="0 0 24 24">
		<circle cx="12" cy="12" r="9" />
		<path d="M12 7v5l3 2" />
	</svg>
);

export const CloseIcon = ({ size = 16 }: { size?: number }) => (
	<svg {...base} width={size} height={size} viewBox="0 0 24 24">
		<path d="m5 5 14 14M19 5 5 19" />
	</svg>
);

export const BackIcon = ({ size = 24 }: { size?: number }) => (
	<svg {...base} width={size} height={size} viewBox="0 0 24 24">
		<path d="M20 12H5m6-6-6 6 6 6" />
	</svg>
);
