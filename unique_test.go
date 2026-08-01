package simplecsv

import (
	"reflect"
	"testing"
)

func TestSimpleCsv_Unique(t *testing.T) {
	tests := []struct {
		name string
		s    SimpleCsv
		want SimpleCsv
	}{
		{
			name: "UniqueRemovesExactDuplicates",
			want: SimpleCsv{
				{"Name", "Age"},
				{"Ana", "30"},
				{"Bob", "25"},
				{"Cid", "30"},
			},
			s: SimpleCsv{
				{"Name", "Age"},
				{"Ana", "30"},
				{"Bob", "25"},
				{"Ana", "30"},
				{"Cid", "30"},
				{"Bob", "25"},
			},
		},
		{
			name: "UniqueKeepsRowsThatDifferInOneCell",
			want: SimpleCsv{
				{"Name", "Age"},
				{"Ana", "30"},
				{"Ana", "31"},
			},
			s: SimpleCsv{
				{"Name", "Age"},
				{"Ana", "30"},
				{"Ana", "31"},
			},
		},
		{
			name: "UniqueIsStable",
			want: SimpleCsv{
				{"Name", "Age"},
				{"Bob", "25"},
				{"Ana", "30"},
				{"Cid", "30"},
			},
			s: SimpleCsv{
				{"Name", "Age"},
				{"Bob", "25"},
				{"Ana", "30"},
				{"Bob", "25"},
				{"Cid", "30"},
				{"Ana", "30"},
			},
		},
		{
			name: "UniqueKeepsEmptyRowsOnce",
			want: SimpleCsv{
				{"Name", "Age"},
				{"", ""},
			},
			s: SimpleCsv{
				{"Name", "Age"},
				{"", ""},
				{"", ""},
			},
		},
		{
			name: "UniqueHeaderOnly",
			want: SimpleCsv{
				{"Name", "Age"},
			},
			s: SimpleCsv{
				{"Name", "Age"},
			},
		},
		{
			name: "UniqueEmpty",
			want: SimpleCsv{},
			s:    SimpleCsv{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.s.Unique(); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SimpleCsv.Unique() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSimpleCsv_UniqueByFields(t *testing.T) {
	type args struct {
		fields []string
	}
	tests := []struct {
		name  string
		s     SimpleCsv
		args  args
		want  SimpleCsv
		want1 bool
	}{
		{
			name: "UniqueByFieldsOneField",
			want: SimpleCsv{
				{"Name", "Age"},
				{"Ana", "30"},
				{"Bob", "25"},
				{"Cid", "30"},
			},
			want1: true,
			s: SimpleCsv{
				{"Name", "Age"},
				{"Ana", "30"},
				{"Bob", "25"},
				{"Ana", "30"},
				{"Cid", "30"},
			},
			args: args{fields: []string{"Name"}},
		},
		{
			name: "UniqueByFieldsKeepsFirstRowPerKey",
			want: SimpleCsv{
				{"email", "name"},
				{"a@b.c", "Ana"},
				{"d@e.f", "Bob"},
			},
			want1: true,
			s: SimpleCsv{
				{"email", "name"},
				{"a@b.c", "Ana"},
				{"d@e.f", "Bob"},
				{"a@b.c", "Cid"},
				{"a@b.c", "Ana"},
			},
			args: args{fields: []string{"email"}},
		},
		{
			name: "UniqueByFieldsCompositeKey",
			want: SimpleCsv{
				{"country", "city", "name"},
				{"PT", "Lisbon", "Ana"},
				{"PT", "Porto", "Bob"},
				{"ES", "Madrid", "Cid"},
			},
			want1: true,
			s: SimpleCsv{
				{"country", "city", "name"},
				{"PT", "Lisbon", "Ana"},
				{"PT", "Porto", "Bob"},
				{"PT", "Lisbon", "Cid"},
				{"ES", "Madrid", "Cid"},
			},
			args: args{fields: []string{"country", "city"}},
		},
		{
			name: "UniqueByFieldsValuesWithColonsDoNotCollide",
			want: SimpleCsv{
				{"code", "value"},
				{"a:b", "1"},
				{"a", "b:1"},
			},
			want1: true,
			s: SimpleCsv{
				{"code", "value"},
				{"a:b", "1"},
				{"a", "b:1"},
				{"a:b", "1"},
				{"a", "b:1"},
			},
			args: args{fields: []string{"code", "value"}},
		},
		{
			name: "UniqueByFieldsHeaderOnly",
			want: SimpleCsv{
				{"Name", "Age"},
			},
			want1: true,
			s: SimpleCsv{
				{"Name", "Age"},
			},
			args: args{fields: []string{"Name"}},
		},
		{
			name:  "UniqueByFieldsEmpty",
			want:  SimpleCsv{},
			want1: false,
			s:     SimpleCsv{},
			args:  args{fields: []string{"Name"}},
		},
		{
			name: "UniqueByFieldsMissingField",
			want: SimpleCsv{
				{"Name", "Age"},
				{"Ana", "30"},
			},
			want1: false,
			s: SimpleCsv{
				{"Name", "Age"},
				{"Ana", "30"},
			},
			args: args{fields: []string{"Book"}},
		},
		{
			name: "UniqueByFieldsNoFields",
			want: SimpleCsv{
				{"Name", "Age"},
				{"Ana", "30"},
			},
			want1: false,
			s: SimpleCsv{
				{"Name", "Age"},
				{"Ana", "30"},
			},
			args: args{fields: []string{}},
		},
		{
			name: "UniqueByFieldsRepeatedFieldName",
			want: SimpleCsv{
				{"Name", "Age"},
				{"Ana", "30"},
			},
			want1: true,
			s: SimpleCsv{
				{"Name", "Age"},
				{"Ana", "30"},
				{"Ana", "31"},
			},
			args: args{fields: []string{"Name", "Name"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got1 := tt.s.UniqueByFields(tt.args.fields...)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SimpleCsv.UniqueByFields() got = %v, want %v", got, tt.want)
			}
			if got1 != tt.want1 {
				t.Errorf("SimpleCsv.UniqueByFields() got1 = %v, want %v", got1, tt.want1)
			}
		})
	}
}

// The original csv is not modified, and the results share no data with it.

func TestUniqueOpsDoNotMutateSource(t *testing.T) {
	want := SimpleCsv{
		{"Name", "Age"},
		{"Ana", "30"},
		{"Bob", "25"},
		{"Ana", "30"},
	}
	s := SimpleCsv{
		{"Name", "Age"},
		{"Ana", "30"},
		{"Bob", "25"},
		{"Ana", "30"},
	}

	got := s.Unique()
	if !reflect.DeepEqual(s, want) {
		t.Errorf("Unique() modified the original csv: %v", s)
	}
	got[0][0] = "CHANGED"
	got[1][0] = "CHANGED"
	if !reflect.DeepEqual(s, want) {
		t.Errorf("mutating Unique result changed source: %v", s)
	}

	got2, ok := s.UniqueByFields("Name")
	if !ok {
		t.Fatalf("UniqueByFields() ok = false, want true")
	}
	if !reflect.DeepEqual(s, want) {
		t.Errorf("UniqueByFields() modified the original csv: %v", s)
	}
	got2[0][0] = "CHANGED"
	got2[1][0] = "CHANGED"
	if !reflect.DeepEqual(s, want) {
		t.Errorf("mutating UniqueByFields result changed source: %v", s)
	}

	failed, ok := s.UniqueByFields("Book")
	if ok || !reflect.DeepEqual(failed, want) {
		t.Fatalf("UniqueByFields() = %v, %v, want unchanged copy, false", failed, ok)
	}
	failed[0][0] = "CHANGED"
	if !reflect.DeepEqual(s, want) {
		t.Errorf("mutating failed UniqueByFields result changed source: %v", s)
	}

	failed, ok = s.UniqueByFields()
	if ok || !reflect.DeepEqual(failed, want) {
		t.Fatalf("UniqueByFields() = %v, %v, want unchanged copy, false", failed, ok)
	}
	failed[0][0] = "CHANGED"
	if !reflect.DeepEqual(s, want) {
		t.Errorf("mutating failed UniqueByFields result changed source: %v", s)
	}
}
