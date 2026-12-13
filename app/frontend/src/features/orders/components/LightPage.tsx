import type { ReactNode } from 'react';

// The orders list and order page are light, unlike the rest of the site. index.css paints the
// background of <main> around this, so that it fills the window.
// shortcut: the light colours are written here and in the orders components; move them to
// tokens.css when a second part of the site needs them.
export default function LightPage({ children }: { children: ReactNode }) {
	return (
		<div className="light-page text-card [color-scheme:light] **:focus-visible:outline-page">
			{children}
		</div>
	);
}
