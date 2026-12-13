import { useEffect, useRef } from 'react';

interface Props {
	label: string;
	cents: number | undefined;
	onCommit: (cents: number | undefined) => void;
}

const toEuros = (cents: number | undefined) => (cents === undefined ? '' : String(cents / 100));

export default function PriceInput({ label, cents, onCommit }: Props) {
	const ref = useRef<HTMLInputElement>(null);

	// Written through the ref, not remounted, so the field keeps focus after Enter.
	useEffect(() => {
		ref.current!.value = toEuros(cents);
	}, [cents]);

	function commit() {
		const text = ref.current!.value.trim().replace(',', '.');
		if (text && !/^\d+(\.\d{0,2})?$/.test(text)) {
			ref.current!.value = toEuros(cents);
			return;
		}
		const next = text ? Math.round(Number(text) * 100) : undefined;
		if (next !== cents) onCommit(next);
	}

	return (
		<input
			ref={ref}
			type="text"
			inputMode="decimal"
			aria-label={label}
			onBlur={commit}
			onKeyDown={(event) => event.key === 'Enter' && commit()}
			className="h-8 w-0 flex-1 bg-black/20 pr-1 pl-4 text-base font-semibold shadow-field"
		/>
	);
}
