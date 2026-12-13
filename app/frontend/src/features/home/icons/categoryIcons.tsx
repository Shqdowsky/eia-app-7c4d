import type { ComponentType } from 'react';

// Our own simple line drawings, not brand logos (D86). `platform`-kind items
// (Steam, Xbox, PlayStation, Nintendo, EA App, Epic Games) all share the one
// generic device glyph: drawing a distinct icon per storefront brand would
// risk echoing its real logo, and the label text already tells them apart.
const base = { 'aria-hidden': true, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', strokeWidth: 2, strokeLinecap: 'round' as const, strokeLinejoin: 'round' as const };

const Game: ComponentType = () => (
	<svg {...base}>
		<rect x="2" y="8" width="20" height="10" rx="5" />
		<path d="M8 11v4M6 13h4" />
		<circle cx="16" cy="12" r="1" fill="currentColor" stroke="none" />
		<circle cx="18.5" cy="14.5" r="1" fill="currentColor" stroke="none" />
	</svg>
);

const Dlc: ComponentType = () => (
	<svg {...base}>
		<rect x="4" y="4" width="16" height="16" rx="2" />
		<path d="M12 8v8M8 12h8" />
	</svg>
);

const Software: ComponentType = () => (
	<svg {...base}>
		<rect x="3" y="5" width="18" height="12" rx="1" />
		<path d="M8 21h8M12 17v4" />
	</svg>
);

const GamePoints: ComponentType = () => (
	<svg {...base}>
		<path d="m12 3 2.6 5.6 6.1.7-4.5 4.2 1.2 6-5.4-3-5.4 3 1.2-6-4.5-4.2 6.1-.7z" />
	</svg>
);

const EgiftCard: ComponentType = () => (
	<svg {...base}>
		<rect x="3" y="7" width="18" height="13" rx="1" />
		<path d="M3 11h18M12 7V5a2 2 0 1 1 2 2h-2a2 2 0 1 1 2-2" />
	</svg>
);

const GamingEcard: ComponentType = () => (
	<svg {...base}>
		<path d="M3 8a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2v2a2 2 0 1 0 0 4v2a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-2a2 2 0 1 0 0-4z" />
	</svg>
);

const Subscription: ComponentType = () => (
	<svg {...base}>
		<path d="M4 12a8 8 0 0 1 13.66-5.66M20 12a8 8 0 0 1-13.66 5.66" />
		<path d="M17 3v4h-4M7 21v-4h4" />
	</svg>
);

const TopUp: ComponentType = () => (
	<svg {...base}>
		<path d="M12 20V8M7 12l5-5 5 5" />
		<path d="M4 20h16" />
	</svg>
);

const Platform: ComponentType = () => (
	<svg {...base}>
		<rect x="3" y="4" width="18" height="12" rx="1" />
		<path d="M8 20h8M12 16v4" />
	</svg>
);

export const GenericCategoryIcon: ComponentType = () => (
	<svg {...base}>
		<rect x="3" y="3" width="8" height="8" rx="1" />
		<rect x="13" y="3" width="8" height="8" rx="1" />
		<rect x="3" y="13" width="8" height="8" rx="1" />
		<rect x="13" y="13" width="8" height="8" rx="1" />
	</svg>
);

export const categoryIcons: Record<string, ComponentType> = {
	game: Game,
	dlc: Dlc,
	software: Software,
	'game-points': GamePoints,
	'egift-card': EgiftCard,
	'gaming-ecard': GamingEcard,
	subscription: Subscription,
	'top-up': TopUp,
	steam: Platform,
	xbox: Platform,
	playstation: Platform,
	nintendo: Platform,
	'ea-app': Platform,
	'epic-games': Platform,
};
