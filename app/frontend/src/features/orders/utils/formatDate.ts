const format = new Intl.DateTimeFormat('en-IE', { dateStyle: 'short', timeStyle: 'short' });

export function formatDate(iso: string) {
	return format.format(new Date(iso));
}
