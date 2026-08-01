package simplecsv

import (
	"reflect"
	"testing"
)

func TestConcatByName(t *testing.T) {
	tests := []struct {
		name  string
		csvs  []SimpleCsv
		want  SimpleCsv
		want1 bool
	}{
		{
			name: "ConcatByNameSameHeadersSameOrder",
			want: SimpleCsv{
				{"Ann", "Ban"},
				{"Moo", "foo"},
				{"Ah", "Eh"},
				{"Ih", "Oh"},
			},
			want1: true,
			csvs: []SimpleCsv{
				{
					{"Ann", "Ban"},
					{"Moo", "foo"},
				},
				{
					{"Ann", "Ban"},
					{"Ah", "Eh"},
					{"Ih", "Oh"},
				},
			},
		},
		{
			name: "ConcatByNameReorderedHeaders",
			want: SimpleCsv{
				{"Ann", "Ban"},
				{"Moo", "foo"},
				{"Ah", "Eh"},
			},
			want1: true,
			csvs: []SimpleCsv{
				{
					{"Ann", "Ban"},
					{"Moo", "foo"},
				},
				{
					{"Ban", "Ann"},
					{"Eh", "Ah"},
				},
			},
		},
		{
			name: "ConcatByNameMissingColumnsPadded",
			want: SimpleCsv{
				{"Ann", "Ban", "Cid"},
				{"Moo", "foo", "1"},
				{"Ah", "x", "2"},
				{"", "Eh", "3"},
			},
			want1: true,
			csvs: []SimpleCsv{
				{
					{"Ann", "Ban", "Cid"},
					{"Moo", "foo", "1"},
					{"Ah", "x", "2"},
				},
				{
					{"Ban", "Cid"},
					{"Eh", "3"},
				},
			},
		},
		{
			name: "ConcatByNameNewHeadersAppended",
			want: SimpleCsv{
				{"Ann", "Ban", "Cid"},
				{"Moo", "foo", ""},
				{"", "Eh", "3"},
			},
			want1: true,
			csvs: []SimpleCsv{
				{
					{"Ann", "Ban"},
					{"Moo", "foo"},
				},
				{
					{"Cid", "Ban"},
					{"3", "Eh"},
				},
			},
		},
		{
			name: "ConcatByNameLeadingEmpty",
			want: SimpleCsv{
				{"Ann", "Ban"},
				{"Moo", "foo"},
			},
			want1: true,
			csvs: []SimpleCsv{
				{},
				{
					{"Ann", "Ban"},
					{"Moo", "foo"},
				},
			},
		},
		{
			name: "ConcatByNameEmptyInMiddle",
			want: SimpleCsv{
				{"Ann", "Ban"},
				{"Moo", "foo"},
				{"Ah", "Eh"},
			},
			want1: true,
			csvs: []SimpleCsv{
				{
					{"Ann", "Ban"},
					{"Moo", "foo"},
				},
				{},
				{
					{"Ann", "Ban"},
					{"Ah", "Eh"},
				},
			},
		},
		{
			name: "ConcatByNameHeaderOnlyFirst",
			want: SimpleCsv{
				{"Ann", "Ban"},
				{"Moo", "foo"},
			},
			want1: true,
			csvs: []SimpleCsv{
				{
					{"Ann", "Ban"},
				},
				{
					{"Ann", "Ban"},
					{"Moo", "foo"},
				},
			},
		},
		{
			name: "ConcatByNameHeaderOnlyLaterAddsColumns",
			want: SimpleCsv{
				{"Ann", "Ban", "Cid"},
				{"1", "2", ""},
			},
			want1: true,
			csvs: []SimpleCsv{
				{
					{"Ann", "Ban"},
					{"1", "2"},
				},
				{
					{"Cid"},
				},
			},
		},
		{
			name:  "ConcatByNameAllEmpty",
			want:  nil,
			want1: false,
			csvs:  []SimpleCsv{{}, {}},
		},
		{
			name:  "ConcatByNameNoArgs",
			want:  nil,
			want1: false,
			csvs:  []SimpleCsv{},
		},
		{
			name:  "ConcatByNameDuplicateHeadersInFirst",
			want:  nil,
			want1: false,
			csvs: []SimpleCsv{
				{
					{"Ann", "Ann"},
					{"Moo", "foo"},
				},
				{
					{"Ann", "Ban"},
					{"Ah", "Eh"},
				},
			},
		},
		{
			name:  "ConcatByNameDuplicateHeadersInLater",
			want:  nil,
			want1: false,
			csvs: []SimpleCsv{
				{
					{"Ann", "Ban"},
					{"Moo", "foo"},
				},
				{
					{"Ann", "Ann"},
					{"Ah", "Eh"},
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got1 := ConcatByName(tt.csvs...)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SimpleCsv.ConcatByName() got = %v, want %v", got, tt.want)
			}
			if got1 != tt.want1 {
				t.Errorf("SimpleCsv.ConcatByName() got1 = %v, want %v", got1, tt.want1)
			}
		})
	}
}

// ConcatByName is equivalent to Concat when every csv has the same header
// names in the same order.
func TestConcatByNameEquivalentToConcat(t *testing.T) {
	day1 := SimpleCsv{
		{"A", "B"},
		{"1", "2"},
		{"3", "4"},
	}
	day2 := SimpleCsv{
		{"A", "B"},
		{"5", "6"},
	}
	concat, concatOK := Concat(day1, day2)
	concatByName, concatByNameOK := ConcatByName(day1, day2)
	if !concatOK || !concatByNameOK {
		t.Fatalf("Concat() ok = %v, ConcatByName() ok = %v, want both true", concatOK, concatByNameOK)
	}
	if !reflect.DeepEqual(concat, concatByName) {
		t.Errorf("ConcatByName() = %v, want %v (same as Concat)", concatByName, concat)
	}
}

// The original csvs are not modified, the result shares no data with them,
// and failure paths return nil and false.
func TestConcatByNameDoesNotMutateSources(t *testing.T) {
	first := SimpleCsv{
		{"Ann", "Ban"},
		{"Moo", "foo"},
	}
	second := SimpleCsv{
		{"Ban", "Cid"},
		{"Eh", "3"},
	}
	firstCopy := SimpleCsv{
		{"Ann", "Ban"},
		{"Moo", "foo"},
	}
	secondCopy := SimpleCsv{
		{"Ban", "Cid"},
		{"Eh", "3"},
	}

	merged, ok := ConcatByName(first, second)
	if !ok {
		t.Fatalf("ConcatByName() ok = false, want true")
	}
	if !reflect.DeepEqual(first, firstCopy) {
		t.Errorf("ConcatByName() modified the first csv: %v", first)
	}
	if !reflect.DeepEqual(second, secondCopy) {
		t.Errorf("ConcatByName() modified the second csv: %v", second)
	}

	merged[0][0] = "CHANGED"
	merged[0][2] = "CHANGED"
	merged[1][1] = "CHANGED"
	if !reflect.DeepEqual(first, firstCopy) {
		t.Errorf("mutating the ConcatByName result changed the first csv: %v", first)
	}
	if !reflect.DeepEqual(second, secondCopy) {
		t.Errorf("mutating the ConcatByName result changed the second csv: %v", second)
	}

	failed, ok := ConcatByName(SimpleCsv{}, SimpleCsv{})
	if ok {
		t.Fatalf("ConcatByName() ok = true, want false for no non-empty csv")
	}
	if failed != nil {
		t.Errorf("ConcatByName() = %v, want nil for no non-empty csv", failed)
	}
}
