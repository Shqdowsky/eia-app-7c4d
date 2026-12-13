import HealthStatus from './HealthStatus';

export default function Footer() {
	return (
		<footer className="bg-surface-deep text-sm text-fg-secondary">
			<div className="mx-auto flex max-w-page flex-wrap justify-between gap-2 px-4 py-6">
				<p>A demo project, not the real Eneba. No real payments.</p>
				<HealthStatus />
			</div>
		</footer>
	);
}
