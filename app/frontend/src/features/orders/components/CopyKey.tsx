import { useState } from 'react';

export default function CopyKey({ value }: { value: string }) {
	const [message, setMessage] = useState('');

	async function copy() {
		// Cleared first, so that copying again is announced again.
		setMessage('');
		try {
			await navigator.clipboard.writeText(value);
			setMessage('Copied');
		} catch {
			// No clipboard without HTTPS or permission.
			setMessage('Could not copy. Select the key and copy it.');
		}
	}

	return (
		<li className="text-center">
			{/* A whole key does not fit beside the button on a phone, so the button goes below. */}
			<div className="flex flex-col items-center justify-center gap-1 md:flex-row md:gap-3">
				<span className="min-w-0 text-base font-extrabold break-all md:text-3xl">{value}</span>
				<button type="button" aria-label={`Copy key ${value}`} onClick={() => void copy()} className="flex size-10 shrink-0 cursor-pointer items-center justify-center hover:text-accent">
					<svg aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" className="size-6">
						<rect x="9" y="7" width="11" height="14" rx="2" />
						<path d="M15 3H6a2 2 0 0 0-2 2v12" />
					</svg>
				</button>
			</div>
			<p role="status" className="min-h-5 text-sm font-semibold text-region">
				{message}
			</p>
		</li>
	);
}
