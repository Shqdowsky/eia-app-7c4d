import { useState } from 'react';
import { Link } from 'react-router';
import { Chevron } from '../../shared';
import { categories, type Category } from './menu';

const ROW = 'flex w-full items-center justify-between gap-2 px-4 py-2 text-left';
const HOVER = 'cursor-pointer hover:text-accent';

// Defined outside the component so React calls it only when the dialog appears.
const showModal = (dialog: HTMLDialogElement | null) => dialog?.showModal();

// A modal <dialog> brings the focus trap, Esc and focus return with it.
function Drawer({ onClose }: { onClose: () => void }) {
	const [trail, setTrail] = useState<Category[]>([]);
	// The submenu just left, so focus goes back to its row.
	const [from, setFrom] = useState<Category>();
	const current = trail.at(-1);
	const title = current?.name ?? 'Categories';

	const close = (element: Element) => element.closest('dialog')!.close();

	return (
		<dialog
			ref={showModal}
			aria-label="Categories"
			onClose={onClose}
			// Only a click on the backdrop has the dialog itself as its target.
			onClick={(event) => event.target === event.currentTarget && event.currentTarget.close()}
			className="h-dvh max-h-none w-80 max-w-full bg-page text-fg shadow-panel backdrop:bg-black/50"
		>
			<div key={`${trail.length} ${title}`} className="flex h-full flex-col">
				<div className="flex items-center gap-2 border-b border-line px-4 py-3">
					{current && (
						<button
							type="button"
							aria-label="Back"
							autoFocus={!from}
							onClick={() => {
								setFrom(current);
								setTrail(trail.slice(0, -1));
							}}
							className={`p-1 ${HOVER}`}
						>
							<Chevron className="-rotate-90" />
						</button>
					)}
					<h2 className="flex-1 font-extrabold">{title}</h2>
					<button
						type="button"
						aria-label="Close menu"
						onClick={(event) => close(event.currentTarget)}
						className={`px-1 text-2xl ${HOVER}`}
					>
						×
					</button>
				</div>
				{/* relative keeps the absolutely positioned sr-only text inside this scroll area, not the dialog's. */}
				<ul className="relative flex-1 overflow-y-auto py-2">
					{(current?.items ?? categories).map((item) => (
						<li key={item.name}>
							{item.items ? (
								<button
									type="button"
									autoFocus={item === from}
									onClick={() => {
										setFrom(undefined);
										setTrail([...trail, item]);
									}}
									className={`${ROW} ${HOVER}`}
								>
									{item.name}
									<Chevron className="rotate-90" />
								</button>
							) : item.query !== undefined ? (
								<Link
									to={{ pathname: '/store', search: `?${new URLSearchParams(item.query)}` }}
									onClick={(event) => close(event.currentTarget)}
									className={`${ROW} ${HOVER}`}
								>
									{item.name}
								</Link>
							) : (
								<span className={`${ROW} text-fg-muted`}>
									{item.name}
									<span className="sr-only"> (not available yet)</span>
								</span>
							)}
						</li>
					))}
				</ul>
			</div>
		</dialog>
	);
}

export default function CategoriesMenu() {
	const [open, setOpen] = useState(false);

	return (
		<>
			<button
				type="button"
				aria-haspopup="dialog"
				onClick={() => setOpen(true)}
				className={`flex items-center gap-2 py-2 ${HOVER}`}
			>
				<svg aria-hidden="true" viewBox="0 0 16 12" className="h-3 w-4">
					<path d="M0 1h16M0 6h16M0 11h16" stroke="currentColor" strokeWidth="2" />
				</svg>
				Categories
			</button>
			{open && <Drawer onClose={() => setOpen(false)} />}
		</>
	);
}
