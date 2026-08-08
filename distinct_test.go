package simplecsv

import (
	"reflect"
	"testing"
)

func TestSimpleCsv_Distinct(t *testing.T) {
	tests := []struct {
		name  string
		s     SimpleCsv
		field string
		want  []string
		want1 bool
	}{
		{
			name: "DistinctFirstSeenOrder",
			want: []string{"PT", "ES", "FR"},
			s: SimpleCsv{
				{"Country", "City"},
				{"PT", "Lisbon"},
				{"ES", "Madrid"},
				{"PT", "Porto"},
				{"FR", "Paris"},
				{"ES", "Bilbao"},
			},
			field: "Country",
			want1: true,
		},
		{
			name: "DistinctSingleValue",
			want: []string{"X"},
			s: SimpleCsv{
				{"Code"},
				{"X"},
				{"X"},
				{"X"},
			},
			field: "Code",
			want1: true,
		},
		{
			name: "DistinctKeepsEmptyValues",
			want: []string{"", "x"},
			s: SimpleCsv{
				{"Code"},
				{""},
				{"x"},
				{""},
			},
			field: "Code",
			want1: true,
		},
		{
			name: "DistinctHeaderCellNotIncluded",
			want: []string{"Country", "PT"},
			s: SimpleCsv{
				{"Country"},
				{"Country"},
				{"PT"},
				{"Country"},
			},
			field: "Country",
			want1: true,
		},
		{
			name: "DistinctHeaderOnly",
			want: []string{},
			s: SimpleCsv{
				{"Country", "City"},
			},
			field: "Country",
			want1: true,
		},
		{
			name:  "DistinctEmpty",
			want:  []string{},
			s:     SimpleCsv{},
			field: "Country",
			want1: false,
		},
		{
			name: "DistinctMissingField",
			want: []string{},
			s: SimpleCsv{
				{"Country", "City"},
				{"PT", "Lisbon"},
			},
			field: "Book",
			want1: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got1 := tt.s.Distinct(tt.field)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SimpleCsv.Distinct() got = %v, want %v", got, tt.want)
			}
			if got1 != tt.want1 {
				t.Errorf("SimpleCsv.Distinct() got1 = %v, want %v", got1, tt.want1)
			}
		})
	}
}

func TestSimpleCsv_ValueCounts(t *testing.T) {
	tests := []struct {
		name  string
		s     SimpleCsv
		field string
		want  SimpleCsv
		want1 bool
	}{
		{
			name: "ValueCountsHappyPath",
			want: SimpleCsv{
				{"value", "count"},
				{"PT", "3"},
				{"ES", "2"},
				{"FR", "1"},
			},
			s: SimpleCsv{
				{"Country", "City"},
				{"PT", "Lisbon"},
				{"ES", "Madrid"},
				{"PT", "Porto"},
				{"FR", "Paris"},
				{"ES", "Bilbao"},
				{"PT", "Braga"},
			},
			field: "Country",
			want1: true,
		},
		{
			name: "ValueCountsCountsEmptyValues",
			want: SimpleCsv{
				{"value", "count"},
				{"", "2"},
				{"x", "1"},
			},
			s: SimpleCsv{
				{"Code"},
				{""},
				{"x"},
				{""},
			},
			field: "Code",
			want1: true,
		},
		{
			name: "ValueCountsHeaderCellNotCounted",
			want: SimpleCsv{
				{"value", "count"},
				{"Country", "2"},
				{"PT", "1"},
			},
			s: SimpleCsv{
				{"Country"},
				{"Country"},
				{"PT"},
				{"Country"},
			},
			field: "Country",
			want1: true,
		},
		{
			name: "ValueCountsHeaderOnly",
			want: SimpleCsv{
				{"value", "count"},
			},
			s: SimpleCsv{
				{"Country", "City"},
			},
			field: "Country",
			want1: true,
		},
		{
			name:  "ValueCountsEmpty",
			want:  SimpleCsv{},
			s:     SimpleCsv{},
			field: "Country",
			want1: false,
		},
		{
			name: "ValueCountsMissingField",
			want: SimpleCsv{
				{"Country", "City"},
				{"PT", "Lisbon"},
			},
			s: SimpleCsv{
				{"Country", "City"},
				{"PT", "Lisbon"},
			},
			field: "Book",
			want1: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got1 := tt.s.ValueCounts(tt.field)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SimpleCsv.ValueCounts() got = %v, want %v", got, tt.want)
			}
			if got1 != tt.want1 {
				t.Errorf("SimpleCsv.ValueCounts() got1 = %v, want %v", got1, tt.want1)
			}
		})
	}
}

// The original csv is not modified, and the results share no data with it.

func TestDistinctValueCountsDoNotMutateSource(t *testing.T) {
	want := SimpleCsv{
		{"Country", "City"},
		{"PT", "Lisbon"},
		{"ES", "Madrid"},
		{"PT", "Porto"},
	}
	s := SimpleCsv{
		{"Country", "City"},
		{"PT", "Lisbon"},
		{"ES", "Madrid"},
		{"PT", "Porto"},
	}

	got, ok := s.Distinct("Country")
	if !ok || !reflect.DeepEqual(got, []string{"PT", "ES"}) {
		t.Fatalf("Distinct() = %v, %v, want [PT ES], true", got, ok)
	}
	got[0] = "CHANGED"
	if !reflect.DeepEqual(s, want) {
		t.Errorf("mutating Distinct result changed source: %v", s)
	}

	got2, ok := s.ValueCounts("Country")
	if !ok {
		t.Fatalf("ValueCounts() ok = false, want true")
	}
	if !reflect.DeepEqual(s, want) {
		t.Errorf("ValueCounts() modified the original csv: %v", s)
	}
	got2[0][0] = "CHANGED"
	got2[1][0] = "CHANGED"
	got2[1][1] = "CHANGED"
	if !reflect.DeepEqual(s, want) {
		t.Errorf("mutating ValueCounts result changed source: %v", s)
	}

	values, ok := s.Distinct("Book")
	if ok || !reflect.DeepEqual(values, []string{}) {
		t.Fatalf("Distinct() = %v, %v, want empty, false", values, ok)
	}

	failed, ok := s.ValueCounts("Book")
	if ok || !reflect.DeepEqual(failed, want) {
		t.Fatalf("ValueCounts() = %v, %v, want unchanged copy, false", failed, ok)
	}
	failed[0][0] = "CHANGED"
	if !reflect.DeepEqual(s, want) {
		t.Errorf("mutating failed ValueCounts result changed source: %v", s)
	}
}

func TestSimpleCsv_FacetCount(t *testing.T) {
	tests := []struct {
		name  string
		s     SimpleCsv
		field string
		want  map[string]int
		want1 bool
	}{
		{
			name: "FacetCountIgnoresCaseByDefault",
			s: SimpleCsv{
				{"Country", "City"},
				{"PT", "Lisbon"},
				{"pt", "Porto"},
				{"PT", "Braga"},
				{"ES", "Madrid"},
			},
			field: "Country",
			want:  map[string]int{"pt": 3, "es": 1},
			want1: true,
		},
		{
			name: "FacetCountGroupsOnlyCaseVariants",
			s: SimpleCsv{
				{"Code"},
				{"Foo"},
				{"foo"},
				{"FOO"},
			},
			field: "Code",
			want:  map[string]int{"foo": 3},
			want1: true,
		},
		{
			name: "FacetCountKeepsEmptyValues",
			s: SimpleCsv{
				{"Code"},
				{""},
				{"x"},
				{""},
			},
			field: "Code",
			want:  map[string]int{"": 2, "x": 1},
			want1: true,
		},
		{
			name: "FacetCountHeaderCellNotIncluded",
			s: SimpleCsv{
				{"Country"},
				{"Country"},
				{"PT"},
				{"country"},
			},
			field: "Country",
			want:  map[string]int{"country": 2, "pt": 1},
			want1: true,
		},
		{
			name: "FacetCountHeaderOnly",
			want: map[string]int{},
			s: SimpleCsv{
				{"Country", "City"},
			},
			field: "Country",
			want1: true,
		},
		{
			name:  "FacetCountEmpty",
			want:  map[string]int{},
			s:     SimpleCsv{},
			field: "Country",
			want1: false,
		},
		{
			name: "FacetCountMissingField",
			want: map[string]int{},
			s: SimpleCsv{
				{"Country", "City"},
				{"PT", "Lisbon"},
			},
			field: "Book",
			want1: false,
		},
		{
			name: "FacetCountEmptyFieldName",
			want: map[string]int{},
			s: SimpleCsv{
				{"Country", "City"},
				{"PT", "Lisbon"},
			},
			field: "",
			want1: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got1 := tt.s.FacetCount(tt.field)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SimpleCsv.FacetCount() got = %v, want %v", got, tt.want)
			}
			if got1 != tt.want1 {
				t.Errorf("SimpleCsv.FacetCount() got1 = %v, want %v", got1, tt.want1)
			}
		})
	}
}

func TestSimpleCsv_FacetCountCaseSensitive(t *testing.T) {
	tests := []struct {
		name  string
		s     SimpleCsv
		field string
		want  map[string]int
		want1 bool
	}{
		{
			name: "FacetCountCaseSensitiveSeparatesCase",
			s: SimpleCsv{
				{"Country", "City"},
				{"PT", "Lisbon"},
				{"pt", "Porto"},
				{"PT", "Braga"},
				{"ES", "Madrid"},
			},
			field: "Country",
			want:  map[string]int{"PT": 2, "pt": 1, "ES": 1},
			want1: true,
		},
		{
			name: "FacetCountCaseSensitiveKeepsEmptyValues",
			s: SimpleCsv{
				{"Code"},
				{""},
				{"x"},
				{""},
			},
			field: "Code",
			want:  map[string]int{"": 2, "x": 1},
			want1: true,
		},
		{
			name: "FacetCountCaseSensitiveHeaderCellNotIncluded",
			s: SimpleCsv{
				{"Country"},
				{"Country"},
				{"PT"},
				{"country"},
			},
			field: "Country",
			want:  map[string]int{"Country": 1, "PT": 1, "country": 1},
			want1: true,
		},
		{
			name: "FacetCountCaseSensitiveHeaderOnly",
			want: map[string]int{},
			s: SimpleCsv{
				{"Country", "City"},
			},
			field: "Country",
			want1: true,
		},
		{
			name:  "FacetCountCaseSensitiveEmpty",
			want:  map[string]int{},
			s:     SimpleCsv{},
			field: "Country",
			want1: false,
		},
		{
			name: "FacetCountCaseSensitiveMissingField",
			want: map[string]int{},
			s: SimpleCsv{
				{"Country", "City"},
				{"PT", "Lisbon"},
			},
			field: "Book",
			want1: false,
		},
		{
			name: "FacetCountCaseSensitiveEmptyFieldName",
			want: map[string]int{},
			s: SimpleCsv{
				{"Country", "City"},
				{"PT", "Lisbon"},
			},
			field: "",
			want1: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got1 := tt.s.FacetCountCaseSensitive(tt.field)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SimpleCsv.FacetCountCaseSensitive() got = %v, want %v", got, tt.want)
			}
			if got1 != tt.want1 {
				t.Errorf("SimpleCsv.FacetCountCaseSensitive() got1 = %v, want %v", got1, tt.want1)
			}
		})
	}
}
