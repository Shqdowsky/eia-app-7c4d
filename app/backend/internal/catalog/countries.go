package catalog

import (
	"slices"
	"strings"
)

const (
	regionGlobal = "Global"
	regionEurope = "Europe"
	regionUS     = "United States"
)

// countryRegions says which region, besides Global, activates in each country.
// An empty region means that only Global products work there.
var countryRegions = map[string]string{
	"Austria": regionEurope, "Belgium": regionEurope, "Bulgaria": regionEurope, "Croatia": regionEurope,
	"Cyprus": regionEurope, "Czechia": regionEurope, "Denmark": regionEurope, "Estonia": regionEurope,
	"Finland": regionEurope, "France": regionEurope, "Germany": regionEurope, "Greece": regionEurope,
	"Hungary": regionEurope, "Iceland": regionEurope, "Ireland": regionEurope, "Italy": regionEurope,
	"Latvia": regionEurope, "Lithuania": regionEurope, "Luxembourg": regionEurope, "Malta": regionEurope,
	"Netherlands": regionEurope, "Norway": regionEurope, "Poland": regionEurope, "Portugal": regionEurope,
	"Romania": regionEurope, "Slovakia": regionEurope, "Slovenia": regionEurope, "Spain": regionEurope,
	"Sweden": regionEurope, "Switzerland": regionEurope, "United Kingdom": regionEurope,

	"United States": regionUS,

	"Australia": "", "Brazil": "", "Canada": "", "India": "", "Japan": "", "Mexico": "", "Turkey": "",
}

// regionsFor returns the regions that activate in at least one of the countries.
// It is empty, and so matches nothing, if no country is known.
func regionsFor(countries []string) []string {
	regions := []string{}
	for _, country := range countries {
		region, known := countryRegions[country]
		if !known {
			continue
		}
		for _, r := range []string{regionGlobal, region} {
			if r != "" && !slices.Contains(regions, r) {
				regions = append(regions, r)
			}
		}
	}
	return regions
}

// countryCounts derives the product count of every country from the counts per region.
// Countries where nothing activates are left out.
func countryCounts(regions []FilterValue) []FilterValue {
	byRegion := map[string]int{}
	for _, r := range regions {
		byRegion[r.Value] = r.Count
	}

	var countries []FilterValue
	for country, region := range countryRegions {
		if count := byRegion[regionGlobal] + byRegion[region]; count > 0 {
			countries = append(countries, FilterValue{Value: country, Count: count})
		}
	}
	slices.SortFunc(countries, func(a, b FilterValue) int { return strings.Compare(a.Value, b.Value) })
	return countries
}
