import type { ReactNode } from 'react';

export const outlineButtonClass = 'flex h-7 w-[12.125rem] cursor-pointer items-center justify-center border border-fg text-[0.9375rem] font-extrabold';

// A banded section is darker and reaches both edges of the window; the shadow paints outside the page column.
const bandClass = 'bg-surface-deep shadow-[0_0_0_100vmax_var(--color-surface-deep)] [clip-path:inset(0_-100vmax)]';

export default function Section({ heading, band, children }: { heading: string; band?: boolean; children: ReactNode }) {
	return (
		<section className={`py-8 ${band ? bandClass : ''}`}>
			<h2 className="text-2xl font-bold lg:text-4xl">{heading}</h2>
			{children}
		</section>
	);
}
