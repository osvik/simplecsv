package simplecsv

import (
	"reflect"
	"strings"
	"testing"
)

func TestSimpleCsv_FilterByField(t *testing.T) {
	type args struct {
		name string
		pred func(value string) bool
	}
	tests := []struct {
		name  string
		s     SimpleCsv
		args  args
		want  SimpleCsv
		want1 bool
	}{
		{
			name: "FilterByFieldKeepsMatchingRows",
			want: SimpleCsv{
				{"Name", "Status"},
				{"Ana", "active"},
				{"Cid", "active"},
			},
			want1: true,
			s: SimpleCsv{
				{"Name", "Status"},
				{"Ana", "active"},
				{"Bob", "off"},
				{"Cid", "active"},
			},
			args: args{
				name: "Status",
				pred: func(value string) bool { return value == "active" },
			},
		},
		{
			name: "FilterByFieldNoMatch",
			want: SimpleCsv{
				{"Name", "Status"},
			},
			want1: true,
			s: SimpleCsv{
				{"Name", "Status"},
				{"Ana", "active"},
			},
			args: args{
				name: "Status",
				pred: func(value string) bool { return false },
			},
		},
		{
			name: "FilterByFieldPredicateNeverSeesHeader",
			want: SimpleCsv{
				{"Status", "Age"},
			},
			want1: true,
			s: SimpleCsv{
				{"Status", "Age"},
				{"active", "30"},
				{"off", "25"},
			},
			args: args{
				name: "Status",
				pred: func(value string) bool { return value == "Status" },
			},
		},
		{
			name: "FilterByFieldHeaderOnly",
			want: SimpleCsv{
				{"Name", "Status"},
			},
			want1: true,
			s: SimpleCsv{
				{"Name", "Status"},
			},
			args: args{
				name: "Status",
				pred: func(value string) bool { return true },
			},
		},
		{
			name: "FilterByFieldMissing",
			want: SimpleCsv{
				{"Name", "Status"},
				{"Ana", "active"},
			},
			want1: false,
			s: SimpleCsv{
				{"Name", "Status"},
				{"Ana", "active"},
			},
			args: args{
				name: "Book",
				pred: func(value string) bool { return true },
			},
		},
		{
			name:  "FilterByFieldEmpty",
			want:  SimpleCsv{},
			want1: false,
			s:     SimpleCsv{},
			args: args{
				name: "Status",
				pred: func(value string) bool { return true },
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got1 := tt.s.FilterByField(tt.args.name, tt.args.pred)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SimpleCsv.FilterByField() got = %v, want %v", got, tt.want)
			}
			if got1 != tt.want1 {
				t.Errorf("SimpleCsv.FilterByField() got1 = %v, want %v", got1, tt.want1)
			}
		})
	}
}

func TestSimpleCsv_Where(t *testing.T) {
	type args struct {
		name  string
		value string
	}
	tests := []struct {
		name  string
		s     SimpleCsv
		args  args
		want  SimpleCsv
		want1 bool
	}{
		{
			name: "WhereKeepsMatchingRows",
			want: SimpleCsv{
				{"Name", "Status"},
				{"Ana", "active"},
				{"Cid", "active"},
			},
			want1: true,
			s: SimpleCsv{
				{"Name", "Status"},
				{"Ana", "active"},
				{"Bob", "off"},
				{"Cid", "active"},
			},
			args: args{name: "Status", value: "active"},
		},
		{
			name: "WhereNoMatch",
			want: SimpleCsv{
				{"Name", "Status"},
			},
			want1: true,
			s: SimpleCsv{
				{"Name", "Status"},
				{"Ana", "active"},
			},
			args: args{name: "Status", value: "gone"},
		},
		{
			name: "WhereCaseSensitive",
			want: SimpleCsv{
				{"Name", "Status"},
				{"Ana", "Active"},
			},
			want1: true,
			s: SimpleCsv{
				{"Name", "Status"},
				{"Ana", "Active"},
				{"Bob", "active"},
			},
			args: args{name: "Status", value: "Active"},
		},
		{
			name: "WhereHeaderNotMatched",
			want: SimpleCsv{
				{"Name", "Status"},
			},
			want1: true,
			s: SimpleCsv{
				{"Name", "Status"},
				{"Ana", "active"},
			},
			args: args{name: "Name", value: "Name"},
		},
		{
			name: "WhereHeaderOnly",
			want: SimpleCsv{
				{"Name", "Status"},
			},
			want1: true,
			s: SimpleCsv{
				{"Name", "Status"},
			},
			args: args{name: "Status", value: "Status"},
		},
		{
			name: "WhereMissing",
			want: SimpleCsv{
				{"Name", "Status"},
				{"Ana", "active"},
			},
			want1: false,
			s: SimpleCsv{
				{"Name", "Status"},
				{"Ana", "active"},
			},
			args: args{name: "Book", value: "active"},
		},
		{
			name:  "WhereEmpty",
			want:  SimpleCsv{},
			want1: false,
			s:     SimpleCsv{},
			args:  args{name: "Status", value: "active"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got1 := tt.s.Where(tt.args.name, tt.args.value)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SimpleCsv.Where() got = %v, want %v", got, tt.want)
			}
			if got1 != tt.want1 {
				t.Errorf("SimpleCsv.Where() got1 = %v, want %v", got1, tt.want1)
			}
		})
	}
}

func TestSimpleCsv_WhereFold(t *testing.T) {
	type args struct {
		name  string
		value string
	}
	tests := []struct {
		name  string
		s     SimpleCsv
		args  args
		want  SimpleCsv
		want1 bool
	}{
		{
			name: "WhereFoldIgnoresCase",
			want: SimpleCsv{
				{"Name", "Status"},
				{"Ana", "Active"},
				{"Bob", "ACTIVE"},
				{"Cid", "active"},
			},
			want1: true,
			s: SimpleCsv{
				{"Name", "Status"},
				{"Ana", "Active"},
				{"Bob", "ACTIVE"},
				{"Cid", "active"},
				{"Dan", "off"},
			},
			args: args{name: "Status", value: "active"},
		},
		{
			name: "WhereFoldNoMatch",
			want: SimpleCsv{
				{"Name", "Status"},
			},
			want1: true,
			s: SimpleCsv{
				{"Name", "Status"},
				{"Ana", "active"},
			},
			args: args{name: "Status", value: "gone"},
		},
		{
			name: "WhereFoldHeaderNotMatched",
			want: SimpleCsv{
				{"Name", "Status"},
			},
			want1: true,
			s: SimpleCsv{
				{"Name", "Status"},
				{"Ana", "active"},
			},
			args: args{name: "Name", value: "name"},
		},
		{
			name: "WhereFoldHeaderOnly",
			want: SimpleCsv{
				{"Name", "Status"},
			},
			want1: true,
			s: SimpleCsv{
				{"Name", "Status"},
			},
			args: args{name: "Status", value: "status"},
		},
		{
			name: "WhereFoldMissing",
			want: SimpleCsv{
				{"Name", "Status"},
				{"Ana", "active"},
			},
			want1: false,
			s: SimpleCsv{
				{"Name", "Status"},
				{"Ana", "active"},
			},
			args: args{name: "Book", value: "active"},
		},
		{
			name:  "WhereFoldEmpty",
			want:  SimpleCsv{},
			want1: false,
			s:     SimpleCsv{},
			args:  args{name: "Status", value: "active"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got1 := tt.s.WhereFold(tt.args.name, tt.args.value)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SimpleCsv.WhereFold() got = %v, want %v", got, tt.want)
			}
			if got1 != tt.want1 {
				t.Errorf("SimpleCsv.WhereFold() got1 = %v, want %v", got1, tt.want1)
			}
		})
	}
}

// The original csv is not modified, and the results share no data with it.

func TestFilterOpsDoNotMutateSource(t *testing.T) {
	want := SimpleCsv{
		{"Name", "Status"},
		{"Ana", "active"},
		{"Bob", "off"},
		{"Cid", "Active"},
	}
	s := SimpleCsv{
		{"Name", "Status"},
		{"Ana", "active"},
		{"Bob", "off"},
		{"Cid", "Active"},
	}

	got, ok := s.FilterByField("Status", func(v string) bool { return strings.EqualFold(v, "active") })
	if !ok {
		t.Fatalf("FilterByField() ok = false, want true")
	}
	if len(got) != 3 {
		t.Errorf("FilterByField() rows = %d, want 3", len(got))
	}
	if !reflect.DeepEqual(s, want) {
		t.Errorf("FilterByField() modified the original csv: %v", s)
	}
	got[0][0] = "CHANGED"
	got[1][0] = "CHANGED"
	if !reflect.DeepEqual(s, want) {
		t.Errorf("mutating FilterByField result changed source: %v", s)
	}

	got, ok = s.Where("Status", "active")
	if !ok {
		t.Fatalf("Where() ok = false, want true")
	}
	if len(got) != 2 {
		t.Errorf("Where() rows = %d, want 2", len(got))
	}
	if !reflect.DeepEqual(s, want) {
		t.Errorf("Where() modified the original csv: %v", s)
	}
	got[0][0] = "CHANGED"
	if !reflect.DeepEqual(s, want) {
		t.Errorf("mutating Where result changed source: %v", s)
	}

	got, ok = s.WhereFold("Status", "ACTIVE")
	if !ok {
		t.Fatalf("WhereFold() ok = false, want true")
	}
	if len(got) != 3 {
		t.Errorf("WhereFold() rows = %d, want 3", len(got))
	}
	if !reflect.DeepEqual(s, want) {
		t.Errorf("WhereFold() modified the original csv: %v", s)
	}
	got[0][0] = "CHANGED"
	got[1][0] = "CHANGED"
	if !reflect.DeepEqual(s, want) {
		t.Errorf("mutating WhereFold result changed source: %v", s)
	}

	failed, ok := s.Where("Book", "active")
	if ok || !reflect.DeepEqual(failed, want) {
		t.Fatalf("Where() = %v, %v, want unchanged copy, false", failed, ok)
	}
	failed[0][0] = "CHANGED"
	if !reflect.DeepEqual(s, want) {
		t.Errorf("mutating failed Where result changed source: %v", s)
	}
}
