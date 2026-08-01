package simplecsv

import (
	"reflect"
	"testing"
)

func TestSimpleCsv_SortByFields(t *testing.T) {
	tests := []struct {
		name      string
		s         SimpleCsv
		fields    []string
		ascending []bool
		want      SimpleCsv
		want1     bool
	}{
		{
			name: "SortByFieldsAscendingAll",
			want: SimpleCsv{
				{"Country", "City", "Amount"},
				{"ES", "Madrid", "5"},
				{"PT", "Lisbon", "30"},
				{"PT", "Porto", "10"},
			},
			s: SimpleCsv{
				{"Country", "City", "Amount"},
				{"PT", "Porto", "10"},
				{"PT", "Lisbon", "30"},
				{"ES", "Madrid", "5"},
			},
			fields:    []string{"Country", "City"},
			ascending: nil,
			want1:     true,
		},
		{
			name: "SortByFieldsMixedAscendingDescending",
			want: SimpleCsv{
				{"Country", "City", "Amount"},
				{"ES", "Madrid", "9"},
				{"PT", "Porto", "30"},
				{"PT", "Lisbon", "10"},
			},
			s: SimpleCsv{
				{"Country", "City", "Amount"},
				{"PT", "Lisbon", "10"},
				{"PT", "Porto", "30"},
				{"ES", "Madrid", "9"},
			},
			fields:    []string{"Country", "City"},
			ascending: []bool{true, false},
			want1:     true,
		},
		{
			name: "SortByFieldsExplicitAllAscending",
			want: SimpleCsv{
				{"Country", "City"},
				{"ES", "Madrid"},
				{"PT", "Lisbon"},
				{"PT", "Porto"},
			},
			s: SimpleCsv{
				{"Country", "City"},
				{"PT", "Porto"},
				{"PT", "Lisbon"},
				{"ES", "Madrid"},
			},
			fields:    []string{"Country", "City"},
			ascending: []bool{true, true},
			want1:     true,
		},
		{
			name: "SortByFieldsNumericSecondKey",
			want: SimpleCsv{
				{"Category", "Amount"},
				{"A", "7"},
				{"A", "30"},
				{"B", "5"},
			},
			s: SimpleCsv{
				{"Category", "Amount"},
				{"B", "5"},
				{"A", "30"},
				{"A", "7"},
			},
			fields:    []string{"Category", "Amount"},
			ascending: []bool{true, true},
			want1:     true,
		},
		{
			name: "SortByFieldsDescendingOnly",
			want: SimpleCsv{
				{"Country", "City"},
				{"PT", "Porto"},
				{"PT", "Lisbon"},
				{"ES", "Madrid"},
			},
			s: SimpleCsv{
				{"Country", "City"},
				{"ES", "Madrid"},
				{"PT", "Porto"},
				{"PT", "Lisbon"},
			},
			fields:    []string{"Country"},
			ascending: []bool{false},
			want1:     true,
		},
		{
			name: "SortByFieldsNumericBeforeText",
			want: SimpleCsv{
				{"Group", "Value"},
				{"x", "7"},
				{"x", "30"},
				{"x", "abc"},
			},
			s: SimpleCsv{
				{"Group", "Value"},
				{"x", "abc"},
				{"x", "30"},
				{"x", "7"},
			},
			fields:    []string{"Group", "Value"},
			ascending: nil,
			want1:     true,
		},
		{
			name: "SortByFieldsStable",
			want: SimpleCsv{
				{"Key", "Seq"},
				{"a", "1"},
				{"a", "2"},
				{"b", "1"},
				{"b", "2"},
			},
			s: SimpleCsv{
				{"Key", "Seq"},
				{"b", "1"},
				{"a", "1"},
				{"b", "2"},
				{"a", "2"},
			},
			fields:    []string{"Key"},
			ascending: nil,
			want1:     true,
		},
		{
			name: "SortByFieldsHeaderOnly",
			want: SimpleCsv{
				{"Country", "City"},
			},
			s: SimpleCsv{
				{"Country", "City"},
			},
			fields:    []string{"Country"},
			ascending: nil,
			want1:     true,
		},
		{
			name:   "SortByFieldsEmptyCsv",
			want:   SimpleCsv{},
			s:      SimpleCsv{},
			fields: []string{"Country"},
			want1:  false,
		},
		{
			name: "SortByFieldsNoFields",
			want: SimpleCsv{
				{"Country", "City"},
				{"PT", "Porto"},
			},
			s: SimpleCsv{
				{"Country", "City"},
				{"PT", "Porto"},
			},
			fields: []string{},
			want1:  false,
		},
		{
			name: "SortByFieldsMissingField",
			want: SimpleCsv{
				{"Country", "City"},
				{"PT", "Porto"},
			},
			s: SimpleCsv{
				{"Country", "City"},
				{"PT", "Porto"},
			},
			fields:    []string{"Country", "Book"},
			ascending: nil,
			want1:     false,
		},
		{
			name: "SortByFieldsAscendingWrongLength",
			want: SimpleCsv{
				{"Country", "City"},
				{"PT", "Porto"},
			},
			s: SimpleCsv{
				{"Country", "City"},
				{"PT", "Porto"},
			},
			fields:    []string{"Country", "City"},
			ascending: []bool{true},
			want1:     false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got1 := tt.s.SortByFields(tt.fields, tt.ascending)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SimpleCsv.SortByFields() got = %v, want %v", got, tt.want)
			}
			if got1 != tt.want1 {
				t.Errorf("SimpleCsv.SortByFields() got1 = %v, want %v", got1, tt.want1)
			}
		})
	}
}

// The original csv is not modified, and the results share no data with it.

func TestSortByFieldsDoesNotMutateSource(t *testing.T) {
	want := SimpleCsv{
		{"Country", "City", "Amount"},
		{"PT", "Porto", "10"},
		{"PT", "Lisbon", "30"},
		{"ES", "Madrid", "5"},
	}
	s := SimpleCsv{
		{"Country", "City", "Amount"},
		{"PT", "Porto", "10"},
		{"PT", "Lisbon", "30"},
		{"ES", "Madrid", "5"},
	}

	got, ok := s.SortByFields([]string{"Country", "City"}, nil)
	if !ok {
		t.Fatalf("SortByFields() ok = false, want true")
	}
	if !reflect.DeepEqual(s, want) {
		t.Errorf("SortByFields() modified the original csv: %v", s)
	}
	got[0][0] = "CHANGED"
	got[1][0] = "CHANGED"
	got[1][2] = "CHANGED"
	if !reflect.DeepEqual(s, want) {
		t.Errorf("mutating SortByFields result changed source: %v", s)
	}

	failed, ok := s.SortByFields([]string{"Book"}, nil)
	if ok || !reflect.DeepEqual(failed, want) {
		t.Fatalf("SortByFields() = %v, %v, want unchanged copy, false", failed, ok)
	}
	failed[0][0] = "CHANGED"
	if !reflect.DeepEqual(s, want) {
		t.Errorf("mutating failed SortByFields result changed source: %v", s)
	}
}
