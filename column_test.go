package simplecsv

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestSimpleCsv_AddEmptyColumn(t *testing.T) {
	type args struct {
		columnName string
	}
	tests := []struct {
		name  string
		s     SimpleCsv
		args  args
		want  SimpleCsv
		want1 bool
	}{
		{name: "AddEmptyColumn",
			want: SimpleCsv{
				{"Ann", "Ban", "Cann", "New"},
				{"Moo", "foo", "soo", ""},
				{"Ah", "Eh", "Ih", ""},
			},
			want1: true,
			s: SimpleCsv{
				{"Ann", "Ban", "Cann"},
				{"Moo", "foo", "soo"},
				{"Ah", "Eh", "Ih"},
			},
			args: args{
				columnName: "New",
			},
		},
		{name: "AddEmptyColumnDuplicate",
			want: SimpleCsv{
				{"Ann", "Ban", "Cann"},
				{"Moo", "foo", "soo"},
			},
			want1: false,
			s: SimpleCsv{
				{"Ann", "Ban", "Cann"},
				{"Moo", "foo", "soo"},
			},
			args: args{
				columnName: "Ann",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got1 := tt.s.AddEmptyColumn(tt.args.columnName)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SimpleCsv.AddEmptyColumn() got = %v, want %v", got, tt.want)
			}
			if got1 != tt.want1 {
				t.Errorf("SimpleCsv.AddEmptyColumn() got1 = %v, want %v", got1, tt.want1)
			}
		})
	}
}

func TestSimpleCsv_RemoveColumn(t *testing.T) {
	type args struct {
		columnPosition int
	}
	tests := []struct {
		name  string
		s     SimpleCsv
		args  args
		want  SimpleCsv
		want1 bool
	}{
		{name: "RemoveColumn1",
			want: SimpleCsv{
				{"Ann", "Cann"},
				{"Moo", "soo"},
				{"Ah", "Ih"},
			},
			want1: true,
			s: SimpleCsv{
				{"Ann", "Ban", "Cann"},
				{"Moo", "foo", "soo"},
				{"Ah", "Eh", "Ih"},
			},
			args: args{
				columnPosition: 1,
			},
		},
		{name: "RemoveColumn2",
			want: SimpleCsv{
				{"Ann", "Ban", "Cann"},
				{"Moo", "foo", "soo"},
				{"Ah", "Eh", "Ih"},
			},
			want1: false,
			s: SimpleCsv{
				{"Ann", "Ban", "Cann"},
				{"Moo", "foo", "soo"},
				{"Ah", "Eh", "Ih"},
			},
			args: args{
				columnPosition: 4,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got1 := tt.s.RemoveColumn(tt.args.columnPosition)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SimpleCsv.RemoveColumn() got = %v, want %v", got, tt.want)
			}
			if got1 != tt.want1 {
				t.Errorf("SimpleCsv.RemoveColumn() got1 = %v, want %v", got1, tt.want1)
			}
		})
	}
}

func TestSimpleCsv_RemoveColumnByName(t *testing.T) {
	type args struct {
		columnName string
	}
	tests := []struct {
		name  string
		s     SimpleCsv
		args  args
		want  SimpleCsv
		want1 bool
	}{
		{name: "RemoveColumnByName1",
			want: SimpleCsv{
				{"Ann", "Cann"},
				{"Moo", "soo"},
				{"Ah", "Ih"},
			},
			want1: true,
			s: SimpleCsv{
				{"Ann", "Ban", "Cann"},
				{"Moo", "foo", "soo"},
				{"Ah", "Eh", "Ih"},
			},
			args: args{
				columnName: "Ban",
			},
		},
		{name: "RemoveColumnByName2",
			want: SimpleCsv{
				{"Ann", "Ban", "Cann"},
				{"Moo", "foo", "soo"},
				{"Ah", "Eh", "Ih"},
			},
			want1: false,
			s: SimpleCsv{
				{"Ann", "Ban", "Cann"},
				{"Moo", "foo", "soo"},
				{"Ah", "Eh", "Ih"},
			},
			args: args{
				columnName: "DontExist",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got1 := tt.s.RemoveColumnByName(tt.args.columnName)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SimpleCsv.RemoveColumnByName() got = %v, want %v", got, tt.want)
			}
			if got1 != tt.want1 {
				t.Errorf("SimpleCsv.RemoveColumnByName() got1 = %v, want %v", got1, tt.want1)
			}
		})
	}
}

func TestSimpleCsv_GetColumn(t *testing.T) {
	type args struct {
		column int
	}
	tests := []struct {
		name  string
		s     SimpleCsv
		args  args
		want  []string
		want1 bool
	}{
		{
			name:  "GetColumn1",
			want:  []string{"foo", "Eh"},
			want1: true,
			args:  args{column: 1},
			s: SimpleCsv{
				{"Ann", "Ban", "Cann"},
				{"Moo", "foo", "soo"},
				{"Ah", "Eh", "Ih"},
			},
		},
		{
			name:  "GetColumnHeaderOnly",
			want:  []string{},
			want1: true,
			args:  args{column: 0},
			s: SimpleCsv{
				{"Ann", "Ban"},
			},
		},
		{
			name:  "GetColumnInvalid",
			want:  []string{},
			want1: false,
			args:  args{column: 4},
			s: SimpleCsv{
				{"Ann", "Ban"},
				{"Moo", "foo"},
			},
		},
		{
			name:  "GetColumnEmpty",
			want:  []string{},
			want1: false,
			args:  args{column: 0},
			s:     SimpleCsv{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got1 := tt.s.GetColumn(tt.args.column)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SimpleCsv.GetColumn() got = %v, want %v", got, tt.want)
			}
			if got1 != tt.want1 {
				t.Errorf("SimpleCsv.GetColumn() got1 = %v, want %v", got1, tt.want1)
			}
		})
	}
}

func TestSimpleCsv_GetColumnByField(t *testing.T) {
	type args struct {
		columnName string
	}
	tests := []struct {
		name  string
		s     SimpleCsv
		args  args
		want  []string
		want1 bool
	}{
		{
			name:  "GetColumnByField1",
			want:  []string{"foo", "Eh"},
			want1: true,
			args:  args{columnName: "Ban"},
			s: SimpleCsv{
				{"Ann", "Ban", "Cann"},
				{"Moo", "foo", "soo"},
				{"Ah", "Eh", "Ih"},
			},
		},
		{
			name:  "GetColumnByFieldMissing",
			want:  []string{},
			want1: false,
			args:  args{columnName: "Book"},
			s: SimpleCsv{
				{"Ann", "Ban", "Cann"},
				{"Moo", "foo", "soo"},
			},
		},
		{
			name:  "GetColumnByFieldEmpty",
			want:  []string{},
			want1: false,
			args:  args{columnName: "Ann"},
			s:     SimpleCsv{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got1 := tt.s.GetColumnByField(tt.args.columnName)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SimpleCsv.GetColumnByField() got = %v, want %v", got, tt.want)
			}
			if got1 != tt.want1 {
				t.Errorf("SimpleCsv.GetColumnByField() got1 = %v, want %v", got1, tt.want1)
			}
		})
	}
}

func TestSimpleCsv_SetColumn(t *testing.T) {
	type args struct {
		column int
		values []string
	}
	tests := []struct {
		name  string
		s     SimpleCsv
		args  args
		want  SimpleCsv
		want1 bool
	}{
		{
			name: "SetColumn1",
			want: SimpleCsv{
				{"Ann", "Ban", "Cann"},
				{"Moo", "x", "soo"},
				{"Ah", "y", "Ih"},
			},
			want1: true,
			s: SimpleCsv{
				{"Ann", "Ban", "Cann"},
				{"Moo", "foo", "soo"},
				{"Ah", "Eh", "Ih"},
			},
			args: args{column: 1, values: []string{"x", "y"}},
		},
		{
			name: "SetColumnWrongLength",
			want: SimpleCsv{
				{"Ann", "Ban", "Cann"},
				{"Moo", "foo", "soo"},
				{"Ah", "Eh", "Ih"},
			},
			want1: false,
			s: SimpleCsv{
				{"Ann", "Ban", "Cann"},
				{"Moo", "foo", "soo"},
				{"Ah", "Eh", "Ih"},
			},
			args: args{column: 1, values: []string{"x"}},
		},
		{
			name: "SetColumnInvalid",
			want: SimpleCsv{
				{"Ann", "Ban", "Cann"},
				{"Moo", "foo", "soo"},
			},
			want1: false,
			s: SimpleCsv{
				{"Ann", "Ban", "Cann"},
				{"Moo", "foo", "soo"},
			},
			args: args{column: 4, values: []string{"x"}},
		},
		{
			name:  "SetColumnEmpty",
			want:  SimpleCsv{},
			want1: false,
			s:     SimpleCsv{},
			args:  args{column: 0, values: []string{}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got1 := tt.s.SetColumn(tt.args.column, tt.args.values)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SimpleCsv.SetColumn() got = %v, want %v", got, tt.want)
			}
			if got1 != tt.want1 {
				t.Errorf("SimpleCsv.SetColumn() got1 = %v, want %v", got1, tt.want1)
			}
		})
	}
}

func TestSimpleCsv_SetColumnByField(t *testing.T) {
	type args struct {
		columnName string
		values     []string
	}
	tests := []struct {
		name  string
		s     SimpleCsv
		args  args
		want  SimpleCsv
		want1 bool
	}{
		{
			name: "SetColumnByField1",
			want: SimpleCsv{
				{"Ann", "Ban", "Cann"},
				{"Moo", "x", "soo"},
				{"Ah", "y", "Ih"},
			},
			want1: true,
			s: SimpleCsv{
				{"Ann", "Ban", "Cann"},
				{"Moo", "foo", "soo"},
				{"Ah", "Eh", "Ih"},
			},
			args: args{columnName: "Ban", values: []string{"x", "y"}},
		},
		{
			name: "SetColumnByFieldMissing",
			want: SimpleCsv{
				{"Ann", "Ban", "Cann"},
				{"Moo", "foo", "soo"},
			},
			want1: false,
			s: SimpleCsv{
				{"Ann", "Ban", "Cann"},
				{"Moo", "foo", "soo"},
			},
			args: args{columnName: "Book", values: []string{"x"}},
		},
		{
			name:  "SetColumnByFieldEmpty",
			want:  SimpleCsv{},
			want1: false,
			s:     SimpleCsv{},
			args:  args{columnName: "Ann", values: []string{}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got1 := tt.s.SetColumnByField(tt.args.columnName, tt.args.values)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SimpleCsv.SetColumnByField() got = %v, want %v", got, tt.want)
			}
			if got1 != tt.want1 {
				t.Errorf("SimpleCsv.SetColumnByField() got1 = %v, want %v", got1, tt.want1)
			}
		})
	}
}

func TestSimpleCsv_MapColumnByField(t *testing.T) {
	upper := func(value string, row int) string {
		return strings.ToUpper(value)
	}
	annotate := func(value string, row int) string {
		return fmt.Sprintf("%s@%d", value, row)
	}
	type args struct {
		columnName string
		fn         func(value string, row int) string
	}
	tests := []struct {
		name  string
		s     SimpleCsv
		args  args
		want  SimpleCsv
		want1 bool
	}{
		{
			name: "MapColumnByField1",
			want: SimpleCsv{
				{"Name", "Age"},
				{"ANA", "30"},
				{"BOB", "7"},
			},
			want1: true,
			s: SimpleCsv{
				{"Name", "Age"},
				{"Ana", "30"},
				{"Bob", "7"},
			},
			args: args{columnName: "Name", fn: upper},
		},
		{
			name: "MapColumnByFieldRowIndex",
			want: SimpleCsv{
				{"Name", "Age"},
				{"Ana@1", "30"},
				{"Bob@2", "7"},
			},
			want1: true,
			s: SimpleCsv{
				{"Name", "Age"},
				{"Ana", "30"},
				{"Bob", "7"},
			},
			args: args{columnName: "Name", fn: annotate},
		},
		{
			name: "MapColumnByFieldHeaderOnly",
			want: SimpleCsv{
				{"Name", "Age"},
			},
			want1: true,
			s: SimpleCsv{
				{"Name", "Age"},
			},
			args: args{columnName: "Name", fn: upper},
		},
		{
			name: "MapColumnByFieldMissing",
			want: SimpleCsv{
				{"Name", "Age"},
				{"Ana", "30"},
			},
			want1: false,
			s: SimpleCsv{
				{"Name", "Age"},
				{"Ana", "30"},
			},
			args: args{columnName: "Book", fn: upper},
		},
		{
			name:  "MapColumnByFieldEmpty",
			want:  SimpleCsv{},
			want1: false,
			s:     SimpleCsv{},
			args:  args{columnName: "Name", fn: upper},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got1 := tt.s.MapColumnByField(tt.args.columnName, tt.args.fn)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SimpleCsv.MapColumnByField() got = %v, want %v", got, tt.want)
			}
			if got1 != tt.want1 {
				t.Errorf("SimpleCsv.MapColumnByField() got1 = %v, want %v", got1, tt.want1)
			}
		})
	}
}

func TestSimpleCsv_FillColumnByField(t *testing.T) {
	type args struct {
		columnName string
		value      string
	}
	tests := []struct {
		name  string
		s     SimpleCsv
		args  args
		want  SimpleCsv
		want1 bool
	}{
		{
			name: "FillColumnByField1",
			want: SimpleCsv{
				{"Name", "Age"},
				{"Ana", "0"},
				{"Bob", "0"},
			},
			want1: true,
			s: SimpleCsv{
				{"Name", "Age"},
				{"Ana", "30"},
				{"Bob", "7"},
			},
			args: args{columnName: "Age", value: "0"},
		},
		{
			name: "FillColumnByFieldMissing",
			want: SimpleCsv{
				{"Name", "Age"},
				{"Ana", "30"},
			},
			want1: false,
			s: SimpleCsv{
				{"Name", "Age"},
				{"Ana", "30"},
			},
			args: args{columnName: "Book", value: "0"},
		},
		{
			name:  "FillColumnByFieldEmpty",
			want:  SimpleCsv{},
			want1: false,
			s:     SimpleCsv{},
			args:  args{columnName: "Age", value: "0"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got1 := tt.s.FillColumnByField(tt.args.columnName, tt.args.value)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SimpleCsv.FillColumnByField() got = %v, want %v", got, tt.want)
			}
			if got1 != tt.want1 {
				t.Errorf("SimpleCsv.FillColumnByField() got1 = %v, want %v", got1, tt.want1)
			}
		})
	}
}

// GetColumn returns a copy and SetColumn copies the values slice, so later
// changes by the caller don't affect the csv.

func TestGetColumnReturnsCopy(t *testing.T) {
	s := SimpleCsv{{"A", "B"}, {"1", "2"}, {"3", "4"}}
	col, ok := s.GetColumn(0)
	if !ok {
		t.Fatalf("GetColumn() ok = false, want true")
	}
	col[0] = "changed"
	if s[1][0] != "1" {
		t.Errorf("GetColumn() aliases the source csv: %v", s)
	}
}

func TestSetColumnCopiesValues(t *testing.T) {
	s := SimpleCsv{{"A", "B"}, {"1", "2"}, {"3", "4"}}
	values := []string{"x", "y"}
	got, ok := s.SetColumn(0, values)
	if !ok {
		t.Fatalf("SetColumn() ok = false, want true")
	}
	values[0] = "changed"
	if got[1][0] != "x" {
		t.Errorf("SetColumn() aliases the values slice: %v", got[1])
	}
}

// The failure paths return an independent copy, so mutating the failed
// result must not change the source csv.

func TestColumnOpsFailureDoesNotAliasReceiver(t *testing.T) {
	s := SimpleCsv{{"A", "B"}, {"1", "2"}}
	want := SimpleCsv{{"A", "B"}, {"1", "2"}}

	got, ok := s.SetColumn(5, []string{"x"})
	if ok {
		t.Fatalf("SetColumn() ok = true, want false")
	}
	got[0][0] = "CHANGED"
	if !reflect.DeepEqual(s, want) {
		t.Errorf("mutating failed SetColumn result changed source: %v", s)
	}

	got, ok = s.SetColumnByField("No", []string{"x"})
	if ok {
		t.Fatalf("SetColumnByField() ok = true, want false")
	}
	got[0][0] = "CHANGED"
	if !reflect.DeepEqual(s, want) {
		t.Errorf("mutating failed SetColumnByField result changed source: %v", s)
	}

	got, ok = s.MapColumnByField("No", func(value string, row int) string { return value })
	if ok {
		t.Fatalf("MapColumnByField() ok = true, want false")
	}
	got[0][0] = "CHANGED"
	if !reflect.DeepEqual(s, want) {
		t.Errorf("mutating failed MapColumnByField result changed source: %v", s)
	}

	got, ok = s.FillColumnByField("No", "x")
	if ok {
		t.Fatalf("FillColumnByField() ok = true, want false")
	}
	got[0][0] = "CHANGED"
	if !reflect.DeepEqual(s, want) {
		t.Errorf("mutating failed FillColumnByField result changed source: %v", s)
	}
}
