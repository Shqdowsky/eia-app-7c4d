import type { ComponentType } from 'react';

// Our own simple line drawings, keyed by the exact genre value the seed data
// uses (see app/backend/internal/catalog/seed_data.go). An unseen genre value
// falls back to GenericGenreIcon.
const base = { 'aria-hidden': true, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', strokeWidth: 2, strokeLinecap: 'round' as const, strokeLinejoin: 'round' as const };

const Action: ComponentType = () => (
	<svg {...base}>
		<path d="M13 2 4 14h6l-1 8 9-12h-6z" />
	</svg>
);

const Adventure: ComponentType = () => (
	<svg {...base}>
		<circle cx="12" cy="12" r="9" />
		<path d="m15 9-2 6-6 2 2-6z" />
	</svg>
);

const Rpg: ComponentType = () => (
	<svg {...base}>
		<path d="M12 3 4 6v6c0 5 3.4 7.8 8 9 4.6-1.2 8-4 8-9V6z" />
	</svg>
);

const Shooter: ComponentType = () => (
	<svg {...base}>
		<circle cx="12" cy="12" r="8" />
		<path d="M12 2v4M12 18v4M2 12h4M18 12h4" />
	</svg>
);

const Strategy: ComponentType = () => (
	<svg {...base}>
		<path d="M12 3v4M9 7h6l2 4-2 4H9l-2-4z" />
		<path d="M12 15v6" />
	</svg>
);

const Simulation: ComponentType = () => (
	<svg {...base}>
		<circle cx="12" cy="12" r="3" />
		<path d="M12 3v3M12 18v3M3 12h3M18 12h3M5.6 5.6l2 2M16.4 16.4l2 2M5.6 18.4l2-2M16.4 7.6l2-2" />
	</svg>
);

const Sports: ComponentType = () => (
	<svg {...base}>
		<circle cx="12" cy="12" r="9" />
		<path d="M3.5 9h17M3.5 15h17M12 3c2.5 2.5 2.5 15.5 0 18M12 3c-2.5 2.5-2.5 15.5 0 18" />
	</svg>
);

const Racing: ComponentType = () => (
	<svg {...base}>
		<path d="M5 3v18" />
		<path d="M5 4h8l-2 3 2 3H5z" />
	</svg>
);

const Puzzle: ComponentType = () => (
	<svg {...base}>
		<path d="M9 4h4a2 2 0 1 1 0 4h4v4a2 2 0 1 1 0 4v4h-4a2 2 0 1 1-4 0H5v-4a2 2 0 1 1 0-4V8H9z" />
	</svg>
);

const Indie: ComponentType = () => (
	<svg {...base}>
		<path d="M12 4 14.5 9.5 20.5 10.3 16 14.3 17.2 20.2 12 17.1 6.8 20.2 8 14.3 3.5 10.3 9.5 9.5Z" />
	</svg>
);

export const GenericGenreIcon: ComponentType = () => (
	<svg {...base}>
		<circle cx="6" cy="6" r="2" />
		<circle cx="18" cy="6" r="2" />
		<circle cx="6" cy="18" r="2" />
		<circle cx="18" cy="18" r="2" />
	</svg>
);

export const genreIcons: Record<string, ComponentType> = {
	Action,
	Adventure,
	RPG: Rpg,
	Shooter,
	Strategy,
	Simulation,
	Sports,
	Racing,
	Puzzle,
	Indie,
};
