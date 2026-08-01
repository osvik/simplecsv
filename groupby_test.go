package simplecsv

import (
	"reflect"
	"testing"
)

func TestSimpleCsv_GroupBy(t *testing.T) {
	tests := []struct {
		name  string
		s     SimpleCsv
		keys  []string
		aggs  []Agg
		want  SimpleCsv
		want1 bool
	}{
		{
			name: "GroupBySumAndCount",
			want: SimpleCsv{
				{"Country", "total", "n"},
				{"PT", "30", "2"},
				{"ES", "5", "1"},
				{"FR", "7", "1"},
			},
			s: SimpleCsv{
				{"Country", "Amount"},
				{"PT", "10"},
				{"ES", "5"},
				{"PT", "20"},
				{"FR", "7"},
			},
			keys: []string{"Country"},
			aggs: []Agg{
				{Field: "Amount", Op: AggSum, As: "total"},
				{Op: AggCount, As: "n"},
			},
			want1: true,
		},
		{
			name: "GroupByCompositeKey",
			want: SimpleCsv{
				{"country", "city", "amount"},
				{"PT", "Lisbon", "30"},
				{"PT", "Porto", "10"},
				{"ES", "Madrid", "5"},
			},
			s: SimpleCsv{
				{"country", "city", "amount"},
				{"PT", "Lisbon", "10"},
				{"PT", "Porto", "10"},
				{"PT", "Lisbon", "20"},
				{"ES", "Madrid", "5"},
			},
			keys: []string{"country", "city"},
			aggs: []Agg{
				{Field: "amount", Op: AggSum, As: "amount"},
			},
			want1: true,
		},
		{
			name: "GroupByMinMax",
			want: SimpleCsv{
				{"Country", "min", "max"},
				{"PT", "-2", "10"},
				{"ES", "", ""},
			},
			s: SimpleCsv{
				{"Country", "Value"},
				{"PT", "10"},
				{"PT", "abc"},
				{"PT", "-2"},
				{"PT", "5"},
				{"ES", "x"},
				{"ES", ""},
			},
			keys: []string{"Country"},
			aggs: []Agg{
				{Field: "Value", Op: AggMin, As: "min"},
				{Field: "Value", Op: AggMax, As: "max"},
			},
			want1: true,
		},
		{
			name: "GroupByMinMaxSkipNaNAndInf",
			want: SimpleCsv{
				{"Country", "min", "max"},
				{"PT", "5", "10"},
			},
			s: SimpleCsv{
				{"Country", "Value"},
				{"PT", "NaN"},
				{"PT", "10"},
				{"PT", "Inf"},
				{"PT", "5"},
				{"PT", "-Inf"},
			},
			keys: []string{"Country"},
			aggs: []Agg{
				{Field: "Value", Op: AggMin, As: "min"},
				{Field: "Value", Op: AggMax, As: "max"},
			},
			want1: true,
		},
		{
			name: "GroupBySumNonNumericCountsAsZero",
			want: SimpleCsv{
				{"Country", "total"},
				{"PT", "15"},
			},
			s: SimpleCsv{
				{"Country", "Amount"},
				{"PT", "10"},
				{"PT", "abc"},
				{"PT", "5"},
			},
			keys: []string{"Country"},
			aggs: []Agg{
				{Field: "Amount", Op: AggSum, As: "total"},
			},
			want1: true,
		},
		{
			name: "GroupBySumNoDecimalNoise",
			want: SimpleCsv{
				{"Country", "total"},
				{"PT", "4"},
			},
			s: SimpleCsv{
				{"Country", "Amount"},
				{"PT", "1.5"},
				{"PT", "2.5"},
			},
			keys: []string{"Country"},
			aggs: []Agg{
				{Field: "Amount", Op: AggSum, As: "total"},
			},
			want1: true,
		},
		{
			name: "GroupByFirstLast",
			want: SimpleCsv{
				{"Country", "first", "last"},
				{"PT", "a", "c"},
			},
			s: SimpleCsv{
				{"Country", "Code"},
				{"PT", "a"},
				{"PT", "b"},
				{"PT", "c"},
			},
			keys: []string{"Country"},
			aggs: []Agg{
				{Field: "Code", Op: AggFirst, As: "first"},
				{Field: "Code", Op: AggLast, As: "last"},
			},
			want1: true,
		},
		{
			name: "GroupByFirstEmptyValueIsKept",
			want: SimpleCsv{
				{"Country", "first"},
				{"PT", ""},
			},
			s: SimpleCsv{
				{"Country", "Code"},
				{"PT", ""},
				{"PT", "b"},
			},
			keys: []string{"Country"},
			aggs: []Agg{
				{Field: "Code", Op: AggFirst, As: "first"},
			},
			want1: true,
		},
		{
			name: "GroupByJoin",
			want: SimpleCsv{
				{"Country", "tags"},
				{"PT", "a,b,a"},
				{"ES", ""},
			},
			s: SimpleCsv{
				{"Country", "Tag"},
				{"PT", "a"},
				{"PT", ""},
				{"PT", "b"},
				{"PT", "a"},
				{"ES", ""},
				{"ES", ""},
			},
			keys: []string{"Country"},
			aggs: []Agg{
				{Field: "Tag", Op: AggJoin, As: "tags"},
			},
			want1: true,
		},
		{
			name: "GroupByCountIgnoresField",
			want: SimpleCsv{
				{"Country", "n"},
				{"PT", "3"},
				{"ES", "1"},
			},
			s: SimpleCsv{
				{"Country", "Amount"},
				{"PT", "10"},
				{"ES", "5"},
				{"PT", "20"},
				{"PT", "7"},
			},
			keys: []string{"Country"},
			aggs: []Agg{
				{Field: "Missing", Op: AggCount, As: "n"},
			},
			want1: true,
		},
		{
			name: "GroupByFirstSeenKeyOrder",
			want: SimpleCsv{
				{"Country", "n"},
				{"ES", "1"},
				{"PT", "1"},
				{"FR", "1"},
			},
			s: SimpleCsv{
				{"Country", "Amount"},
				{"ES", "5"},
				{"PT", "10"},
				{"FR", "7"},
			},
			keys: []string{"Country"},
			aggs: []Agg{
				{Op: AggCount, As: "n"},
			},
			want1: true,
		},
		{
			name: "GroupByKeyValuesWithColonsDoNotCollide",
			want: SimpleCsv{
				{"a", "b", "n"},
				{"x:y", "z", "2"},
				{"x", "y:z", "1"},
			},
			s: SimpleCsv{
				{"a", "b", "n"},
				{"x:y", "z", "1"},
				{"x", "y:z", "1"},
				{"x:y", "z", "1"},
			},
			keys: []string{"a", "b"},
			aggs: []Agg{
				{Op: AggCount, As: "n"},
			},
			want1: true,
		},
		{
			name: "GroupByHeaderOnly",
			want: SimpleCsv{
				{"Country", "n"},
			},
			s: SimpleCsv{
				{"Country", "Amount"},
			},
			keys: []string{"Country"},
			aggs: []Agg{
				{Op: AggCount, As: "n"},
			},
			want1: true,
		},
		{
			name:  "GroupByEmptyCsv",
			want:  SimpleCsv{},
			s:     SimpleCsv{},
			keys:  []string{"Country"},
			aggs:  []Agg{{Op: AggCount, As: "n"}},
			want1: false,
		},
		{
			name: "GroupByMissingKeyField",
			want: SimpleCsv{
				{"Country", "Amount"},
				{"PT", "10"},
			},
			s: SimpleCsv{
				{"Country", "Amount"},
				{"PT", "10"},
			},
			keys:  []string{"Book"},
			aggs:  []Agg{{Op: AggCount, As: "n"}},
			want1: false,
		},
		{
			name: "GroupByMissingAggField",
			want: SimpleCsv{
				{"Country", "Amount"},
				{"PT", "10"},
			},
			s: SimpleCsv{
				{"Country", "Amount"},
				{"PT", "10"},
			},
			keys: []string{"Country"},
			aggs: []Agg{
				{Field: "Book", Op: AggSum, As: "total"},
			},
			want1: false,
		},
		{
			name: "GroupByNoKeys",
			want: SimpleCsv{
				{"Country", "Amount"},
				{"PT", "10"},
			},
			s: SimpleCsv{
				{"Country", "Amount"},
				{"PT", "10"},
			},
			keys:  []string{},
			aggs:  []Agg{{Op: AggCount, As: "n"}},
			want1: false,
		},
		{
			name: "GroupByNoAggs",
			want: SimpleCsv{
				{"Country", "Amount"},
				{"PT", "10"},
			},
			s: SimpleCsv{
				{"Country", "Amount"},
				{"PT", "10"},
			},
			keys:  []string{"Country"},
			aggs:  []Agg{},
			want1: false,
		},
		{
			name: "GroupByDuplicateKeyNames",
			want: SimpleCsv{
				{"Country", "Amount"},
				{"PT", "10"},
			},
			s: SimpleCsv{
				{"Country", "Amount"},
				{"PT", "10"},
			},
			keys:  []string{"Country", "Country"},
			aggs:  []Agg{{Op: AggCount, As: "n"}},
			want1: false,
		},
		{
			name: "GroupByDuplicateAs",
			want: SimpleCsv{
				{"Country", "Amount"},
				{"PT", "10"},
			},
			s: SimpleCsv{
				{"Country", "Amount"},
				{"PT", "10"},
			},
			keys: []string{"Country"},
			aggs: []Agg{
				{Op: AggCount, As: "n"},
				{Op: AggCount, As: "n"},
			},
			want1: false,
		},
		{
			name: "GroupByAsCollidesWithKey",
			want: SimpleCsv{
				{"Country", "Amount"},
				{"PT", "10"},
			},
			s: SimpleCsv{
				{"Country", "Amount"},
				{"PT", "10"},
			},
			keys: []string{"Country"},
			aggs: []Agg{
				{Op: AggCount, As: "Country"},
			},
			want1: false,
		},
		{
			name: "GroupByEmptyAs",
			want: SimpleCsv{
				{"Country", "Amount"},
				{"PT", "10"},
			},
			s: SimpleCsv{
				{"Country", "Amount"},
				{"PT", "10"},
			},
			keys: []string{"Country"},
			aggs: []Agg{
				{Op: AggCount, As: ""},
			},
			want1: false,
		},
		{
			name: "GroupByInvalidOp",
			want: SimpleCsv{
				{"Country", "Amount"},
				{"PT", "10"},
			},
			s: SimpleCsv{
				{"Country", "Amount"},
				{"PT", "10"},
			},
			keys: []string{"Country"},
			aggs: []Agg{
				{Field: "Amount", Op: AggOp(42), As: "x"},
			},
			want1: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got1 := tt.s.GroupBy(tt.keys, tt.aggs)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SimpleCsv.GroupBy() got = %v, want %v", got, tt.want)
			}
			if got1 != tt.want1 {
				t.Errorf("SimpleCsv.GroupBy() got1 = %v, want %v", got1, tt.want1)
			}
		})
	}
}

// The original csv is not modified, and the results share no data with it.

func TestGroupByDoesNotMutateSource(t *testing.T) {
	want := SimpleCsv{
		{"Country", "Amount"},
		{"PT", "10"},
		{"ES", "5"},
		{"PT", "20"},
	}
	s := SimpleCsv{
		{"Country", "Amount"},
		{"PT", "10"},
		{"ES", "5"},
		{"PT", "20"},
	}

	got, ok := s.GroupBy(
		[]string{"Country"},
		[]Agg{{Field: "Amount", Op: AggSum, As: "total"}},
	)
	if !ok {
		t.Fatalf("GroupBy() ok = false, want true")
	}
	if !reflect.DeepEqual(s, want) {
		t.Errorf("GroupBy() modified the original csv: %v", s)
	}
	got[0][0] = "CHANGED"
	got[1][0] = "CHANGED"
	got[1][1] = "CHANGED"
	if !reflect.DeepEqual(s, want) {
		t.Errorf("mutating GroupBy result changed source: %v", s)
	}

	failed, ok := s.GroupBy([]string{"Book"}, []Agg{{Op: AggCount, As: "n"}})
	if ok || !reflect.DeepEqual(failed, want) {
		t.Fatalf("GroupBy() = %v, %v, want unchanged copy, false", failed, ok)
	}
	failed[0][0] = "CHANGED"
	if !reflect.DeepEqual(s, want) {
		t.Errorf("mutating failed GroupBy result changed source: %v", s)
	}
}
