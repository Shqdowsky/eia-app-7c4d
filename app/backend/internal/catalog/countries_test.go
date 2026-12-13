package catalog

import (
	"slices"
	"testing"
)

func TestRegionsFor(t *testing.T) {
	tests := []struct {
		countries []string
		want      []string
	}{
		{[]string{"Germany"}, []string{"Global", "Europe"}},
		{[]string{"United States"}, []string{"Global", "United States"}},
		{[]string{"Japan"}, []string{"Global"}},
		{[]string{"Spain", "France", "United States"}, []string{"Global", "Europe", "United States"}},
		{[]string{"Narnia"}, []string{}},
	}
	for _, tt := range tests {
		if got := regionsFor(tt.countries); !slices.Equal(got, tt.want) {
			t.Errorf("regionsFor(%v) = %v, want %v", tt.countries, got, tt.want)
		}
	}
}

func TestCountryCounts(t *testing.T) {
	counts := map[string]int{}
	var names []string
	for _, c := range countryCounts([]FilterValue{{"Europe", 2}, {"Global", 3}, {"United States", 4}}) {
		counts[c.Value] = c.Count
		names = append(names, c.Value)
	}

	for country, want := range map[string]int{"Germany": 5, "United States": 7, "Japan": 3} {
		if counts[country] != want {
			t.Errorf("%s = %d, want %d", country, counts[country], want)
		}
	}
	if !slices.IsSorted(names) {
		t.Errorf("countries are not sorted: %v", names)
	}

	onlyEurope := countryCounts([]FilterValue{{"Europe", 1}})
	if slices.ContainsFunc(onlyEurope, func(c FilterValue) bool { return c.Value == "Japan" }) {
		t.Error("a country with no products is listed")
	}
}
