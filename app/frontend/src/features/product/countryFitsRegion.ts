// Mirrors the country -> region rule documented for the `country` filter in api/openapi.yaml
// (Global everywhere, plus Europe in European countries or United States in the US). No
// endpoint exposes this mapping (it is backend-internal, in
// app/backend/internal/catalog/countries.go), so it is duplicated here; ask the team-lead
// before relying on it for anything beyond this tick/cross check.
const EUROPEAN_COUNTRIES = new Set([
	'Austria', 'Belgium', 'Bulgaria', 'Croatia', 'Cyprus', 'Czechia', 'Denmark', 'Estonia',
	'Finland', 'France', 'Germany', 'Greece', 'Hungary', 'Iceland', 'Ireland', 'Italy',
	'Latvia', 'Lithuania', 'Luxembourg', 'Malta', 'Netherlands', 'Norway', 'Poland', 'Portugal',
	'Romania', 'Slovakia', 'Slovenia', 'Spain', 'Sweden', 'Switzerland', 'United Kingdom',
]);

export function countryFitsRegion(region: string, country: string): boolean {
	if (region === 'Global') return true;
	if (region === 'Europe') return EUROPEAN_COUNTRIES.has(country);
	if (region === 'United States') return country === 'United States';
	return false;
}
