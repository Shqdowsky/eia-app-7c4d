export default function ComingSoonPage({ title }: { title: string }) {
	return (
		<>
			<h1 className="mb-4 text-4xl font-bold">{title}</h1>
			<p className="text-fg-secondary">Coming soon.</p>
		</>
	);
}
