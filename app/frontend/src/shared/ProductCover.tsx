function hue(name: string) {
	return [...name].reduce((sum, letter) => (sum * 31 + letter.charCodeAt(0)) % 360, 0);
}

function initials(name: string) {
	const firsts = name.split(/[\s:-]+/).map((word) => word.match(/[\p{L}\p{N}]/u)?.[0] ?? '');
	return firsts.join('').slice(0, 3).toUpperCase();
}

interface Props {
	name: string;
	coverUrl: string | null;
	className?: string;
}

// A product with no cover_url (Phase 1 data) gets a placeholder: initials on a colour from its name.
export default function ProductCover({ name, coverUrl, className = '' }: Props) {
	if (coverUrl) {
		return <img src={coverUrl} alt="" loading="lazy" className={`object-cover ${className}`} />;
	}

	return (
		<div
			aria-hidden="true"
			className={`flex items-center justify-center font-extrabold ${className}`}
			style={{ backgroundColor: `hsl(${hue(name)} 45% 30%)` }}
		>
			{initials(name)}
		</div>
	);
}
