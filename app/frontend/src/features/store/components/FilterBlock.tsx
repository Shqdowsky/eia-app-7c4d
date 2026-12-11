import { useId, useState, type ReactNode } from 'react';
import { Chevron } from '../../../shared';

interface Props {
	title: string;
	selected?: number;
	children: ReactNode;
}

export default function FilterBlock({ title, selected = 0, children }: Props) {
	const [open, setOpen] = useState(true);
	const contentId = useId();

	return (
		<fieldset className={`border-b-2 border-page bg-surface ${open ? 'pb-4' : ''}`}>
			<legend className="float-left w-full">
				<h2>
					<button
						type="button"
						aria-expanded={open}
						aria-controls={contentId}
						onClick={() => setOpen(!open)}
						className={`flex w-full cursor-pointer items-center gap-2 px-4 pt-3 text-left leading-[1.4] font-extrabold ${open ? 'pb-2' : 'pb-3'}`}
					>
						<span className="flex-1">{title}</span>
						{selected > 0 && (
							<span className="flex h-[1.125rem] min-w-[1.125rem] items-center justify-center rounded-pill bg-accent px-0.5 text-xs text-surface-deep">
								{selected}
								<span className="sr-only"> selected</span>
							</span>
						)}
						<Chevron className={open ? '' : 'rotate-180'} />
					</button>
				</h2>
			</legend>
			<div id={contentId} hidden={!open} className="clear-both px-4">
				{children}
			</div>
		</fieldset>
	);
}
