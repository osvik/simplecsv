package simplecsv

import (
	"reflect"
	"strconv"
	"testing"
)

func TestSimpleCsv_AddEmptyColumnAt(t *testing.T) {
	type args struct {
		columnName string
		index      int
	}
	tests := []struct {
		name  string
		s     SimpleCsv
		args  args
		want  SimpleCsv
		want1 bool
	}{
		{
			name: "AddEmptyColumnAtMiddle",
			want: SimpleCsv{
				{"A", "X", "B", "C"},
				{"1", "", "2", "3"},
				{"4", "", "5", "6"},
			},
			want1: true,
			s: SimpleCsv{
				{"A", "B", "C"},
				{"1", "2", "3"},
				{"4", "5", "6"},
			},
			args: args{columnName: "X", index: 1},
		},
		{
			name: "AddEmptyColumnAtStart",
			want: SimpleCsv{
				{"X", "A", "B"},
				{"", "1", "2"},
			},
			want1: true,
			s: SimpleCsv{
				{"A", "B"},
				{"1", "2"},
			},
			args: args{columnName: "X", index: 0},
		},
		{
			name: "AddEmptyColumnAtEnd",
			want: SimpleCsv{
				{"A", "B", "X"},
				{"1", "2", ""},
			},
			want1: true,
			s: SimpleCsv{
				{"A", "B"},
				{"1", "2"},
			},
			args: args{columnName: "X", index: 2},
		},
		{
			name: "AddEmptyColumnAtHeaderOnly",
			want: SimpleCsv{
				{"A", "X", "B"},
			},
			want1: true,
			s: SimpleCsv{
				{"A", "B"},
			},
			args: args{columnName: "X", index: 1},
		},
		{
			name: "AddEmptyColumnAtEmptyCsv",
			want: SimpleCsv{},
			s:    SimpleCsv{},
			args: args{columnName: "X", index: 0},
		},
		{
			name: "AddEmptyColumnAtDuplicateName",
			want: SimpleCsv{
				{"A", "B"},
				{"1", "2"},
			},
			want1: false,
			s: SimpleCsv{
				{"A", "B"},
				{"1", "2"},
			},
			args: args{columnName: "A", index: 1},
		},
		{
			name: "AddEmptyColumnAtNegativeIndex",
			want: SimpleCsv{
				{"A", "B"},
				{"1", "2"},
			},
			want1: false,
			s: SimpleCsv{
				{"A", "B"},
				{"1", "2"},
			},
			args: args{columnName: "X", index: -1},
		},
		{
			name: "AddEmptyColumnAtIndexBeyondEnd",
			want: SimpleCsv{
				{"A", "B"},
				{"1", "2"},
			},
			want1: false,
			s: SimpleCsv{
				{"A", "B"},
				{"1", "2"},
			},
			args: args{columnName: "X", index: 3},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got1 := tt.s.AddEmptyColumnAt(tt.args.columnName, tt.args.index)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SimpleCsv.AddEmptyColumnAt() got = %v, want %v", got, tt.want)
			}
			if got1 != tt.want1 {
				t.Errorf("SimpleCsv.AddEmptyColumnAt() got1 = %v, want %v", got1, tt.want1)
			}
		})
	}
}

func TestSimpleCsv_AddColumnByField(t *testing.T) {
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
			name: "AddColumnByField1",
			want: SimpleCsv{
				{"A", "B", "X"},
				{"1", "2", "x"},
				{"3", "4", "y"},
			},
			want1: true,
			s: SimpleCsv{
				{"A", "B"},
				{"1", "2"},
				{"3", "4"},
			},
			args: args{columnName: "X", values: []string{"x", "y"}},
		},
		{
			name: "AddColumnByFieldHeaderOnly",
			want: SimpleCsv{
				{"A", "B", "X"},
			},
			want1: true,
			s: SimpleCsv{
				{"A", "B"},
			},
			args: args{columnName: "X", values: []string{}},
		},
		{
			name: "AddColumnByFieldEmptyCsv",
			want: SimpleCsv{},
			s:    SimpleCsv{},
			args: args{columnName: "X", values: []string{}},
		},
		{
			name: "AddColumnByFieldDuplicateName",
			want: SimpleCsv{
				{"A", "B"},
				{"1", "2"},
			},
			want1: false,
			s: SimpleCsv{
				{"A", "B"},
				{"1", "2"},
			},
			args: args{columnName: "A", values: []string{"x", "y"}},
		},
		{
			name: "AddColumnByFieldWrongLength",
			want: SimpleCsv{
				{"A", "B"},
				{"1", "2"},
				{"3", "4"},
			},
			want1: false,
			s: SimpleCsv{
				{"A", "B"},
				{"1", "2"},
				{"3", "4"},
			},
			args: args{columnName: "X", values: []string{"x"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got1 := tt.s.AddColumnByField(tt.args.columnName, tt.args.values)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SimpleCsv.AddColumnByField() got = %v, want %v", got, tt.want)
			}
			if got1 != tt.want1 {
				t.Errorf("SimpleCsv.AddColumnByField() got1 = %v, want %v", got1, tt.want1)
			}
		})
	}
}

func TestSimpleCsv_AddComputedColumn(t *testing.T) {
	type args struct {
		columnName string
		fn         func(row map[string]string) string
	}
	tests := []struct {
		name  string
		s     SimpleCsv
		args  args
		want  SimpleCsv
		want1 bool
	}{
		{
			name: "AddComputedColumnFromTwoFields",
			want: SimpleCsv{
				{"first", "last", "full_name"},
				{"Ana", "Lopez", "Ana Lopez"},
				{"Bob", "Smith", "Bob Smith"},
			},
			want1: true,
			s: SimpleCsv{
				{"first", "last"},
				{"Ana", "Lopez"},
				{"Bob", "Smith"},
			},
			args: args{
				columnName: "full_name",
				fn: func(row map[string]string) string {
					return row["first"] + " " + row["last"]
				},
			},
		},
		{
			name: "AddComputedColumnArithmetic",
			want: SimpleCsv{
				{"price", "qty", "total"},
				{"2.5", "4", "10"},
				{"3", "7", "21"},
			},
			want1: true,
			s: SimpleCsv{
				{"price", "qty"},
				{"2.5", "4"},
				{"3", "7"},
			},
			args: args{
				columnName: "total",
				fn: func(row map[string]string) string {
					p, _ := strconv.ParseFloat(row["price"], 64)
					q, _ := strconv.ParseFloat(row["qty"], 64)
					return strconv.FormatFloat(p*q, 'f', -1, 64)
				},
			},
		},
		{
			name: "AddComputedColumnHeaderOnly",
			want: SimpleCsv{
				{"first", "full_name"},
			},
			want1: true,
			s: SimpleCsv{
				{"first"},
			},
			args: args{
				columnName: "full_name",
				fn: func(row map[string]string) string {
					t.Fatalf("fn must not be called on a header-only csv")
					return ""
				},
			},
		},
		{
			name:  "AddComputedColumnEmptyCsv",
			want:  SimpleCsv{},
			want1: false,
			s:     SimpleCsv{},
			args: args{
				columnName: "full_name",
				fn: func(row map[string]string) string {
					return "x"
				},
			},
		},
		{
			name: "AddComputedColumnDuplicateName",
			want: SimpleCsv{
				{"first", "last"},
				{"Ana", "Lopez"},
			},
			want1: false,
			s: SimpleCsv{
				{"first", "last"},
				{"Ana", "Lopez"},
			},
			args: args{
				columnName: "first",
				fn: func(row map[string]string) string {
					return "x"
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got1 := tt.s.AddComputedColumn(tt.args.columnName, tt.args.fn)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SimpleCsv.AddComputedColumn() got = %v, want %v", got, tt.want)
			}
			if got1 != tt.want1 {
				t.Errorf("SimpleCsv.AddComputedColumn() got1 = %v, want %v", got1, tt.want1)
			}
		})
	}
}

func TestSimpleCsv_RenameHeaders(t *testing.T) {
	tests := []struct {
		name  string
		s     SimpleCsv
		pairs map[string]string
		want  SimpleCsv
		want1 bool
	}{
		{
			name: "RenameHeadersSeveral",
			want: SimpleCsv{
				{"ID", "full_name", "age"},
				{"1", "Ana", "30"},
			},
			s: SimpleCsv{
				{"id", "name", "age"},
				{"1", "Ana", "30"},
			},
			pairs: map[string]string{"id": "ID", "name": "full_name"},
			want1: true,
		},
		{
			name: "RenameHeadersSwap",
			want: SimpleCsv{
				{"name", "id", "age"},
				{"1", "Ana", "30"},
			},
			s: SimpleCsv{
				{"id", "name", "age"},
				{"1", "Ana", "30"},
			},
			pairs: map[string]string{"id": "name", "name": "id"},
			want1: true,
		},
		{
			name: "RenameHeadersToOwnName",
			want: SimpleCsv{
				{"id", "name", "age"},
				{"1", "Ana", "30"},
			},
			s: SimpleCsv{
				{"id", "name", "age"},
				{"1", "Ana", "30"},
			},
			pairs: map[string]string{"id": "id"},
			want1: true,
		},
		{
			name: "RenameHeadersEmptyMap",
			want: SimpleCsv{
				{"id", "name", "age"},
				{"1", "Ana", "30"},
			},
			s: SimpleCsv{
				{"id", "name", "age"},
				{"1", "Ana", "30"},
			},
			pairs: map[string]string{},
			want1: true,
		},
		{
			name: "RenameHeadersHeaderOnly",
			want: SimpleCsv{
				{"ID", "name"},
			},
			s: SimpleCsv{
				{"id", "name"},
			},
			pairs: map[string]string{"id": "ID"},
			want1: true,
		},
		{
			name:  "RenameHeadersEmptyCsv",
			want:  SimpleCsv{},
			s:     SimpleCsv{},
			pairs: map[string]string{"id": "ID"},
			want1: false,
		},
		{
			name: "RenameHeadersMissingSource",
			want: SimpleCsv{
				{"id", "name"},
				{"1", "Ana"},
			},
			s: SimpleCsv{
				{"id", "name"},
				{"1", "Ana"},
			},
			pairs: map[string]string{"book": "ID"},
			want1: false,
		},
		{
			name: "RenameHeadersDuplicateTarget",
			want: SimpleCsv{
				{"id", "name", "age"},
				{"1", "Ana", "30"},
			},
			s: SimpleCsv{
				{"id", "name", "age"},
				{"1", "Ana", "30"},
			},
			pairs: map[string]string{"id": "name", "name": "name"},
			want1: false,
		},
		{
			name: "RenameHeadersCollidesWithUnrenamedHeader",
			want: SimpleCsv{
				{"id", "name", "age"},
				{"1", "Ana", "30"},
			},
			s: SimpleCsv{
				{"id", "name", "age"},
				{"1", "Ana", "30"},
			},
			pairs: map[string]string{"age": "id"},
			want1: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got1 := tt.s.RenameHeaders(tt.pairs)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SimpleCsv.RenameHeaders() got = %v, want %v", got, tt.want)
			}
			if got1 != tt.want1 {
				t.Errorf("SimpleCsv.RenameHeaders() got1 = %v, want %v", got1, tt.want1)
			}
		})
	}
}

func TestSimpleCsv_MoveColumn(t *testing.T) {
	type args struct {
		columnName string
		newIndex   int
	}
	tests := []struct {
		name  string
		s     SimpleCsv
		args  args
		want  SimpleCsv
		want1 bool
	}{
		{
			name: "MoveColumnToFront",
			want: SimpleCsv{
				{"C", "A", "B"},
				{"3", "1", "2"},
				{"6", "4", "5"},
			},
			want1: true,
			s: SimpleCsv{
				{"A", "B", "C"},
				{"1", "2", "3"},
				{"4", "5", "6"},
			},
			args: args{columnName: "C", newIndex: 0},
		},
		{
			name: "MoveColumnToBack",
			want: SimpleCsv{
				{"B", "C", "A"},
				{"2", "3", "1"},
				{"5", "6", "4"},
			},
			want1: true,
			s: SimpleCsv{
				{"A", "B", "C"},
				{"1", "2", "3"},
				{"4", "5", "6"},
			},
			args: args{columnName: "A", newIndex: 2},
		},
		{
			name: "MoveColumnToMiddle",
			want: SimpleCsv{
				{"A", "C", "B"},
				{"1", "3", "2"},
				{"4", "6", "5"},
			},
			want1: true,
			s: SimpleCsv{
				{"A", "B", "C"},
				{"1", "2", "3"},
				{"4", "5", "6"},
			},
			args: args{columnName: "C", newIndex: 1},
		},
		{
			name: "MoveColumnToOwnPosition",
			want: SimpleCsv{
				{"A", "B", "C"},
				{"1", "2", "3"},
				{"4", "5", "6"},
			},
			want1: true,
			s: SimpleCsv{
				{"A", "B", "C"},
				{"1", "2", "3"},
				{"4", "5", "6"},
			},
			args: args{columnName: "B", newIndex: 1},
		},
		{
			name: "MoveColumnHeaderOnly",
			want: SimpleCsv{
				{"C", "A", "B"},
			},
			want1: true,
			s: SimpleCsv{
				{"A", "B", "C"},
			},
			args: args{columnName: "C", newIndex: 0},
		},
		{
			name:  "MoveColumnEmptyCsv",
			want:  SimpleCsv{},
			s:     SimpleCsv{},
			args:  args{columnName: "A", newIndex: 0},
			want1: false,
		},
		{
			name: "MoveColumnMissingName",
			want: SimpleCsv{
				{"A", "B"},
				{"1", "2"},
			},
			want1: false,
			s: SimpleCsv{
				{"A", "B"},
				{"1", "2"},
			},
			args: args{columnName: "Book", newIndex: 0},
		},
		{
			name: "MoveColumnNegativeIndex",
			want: SimpleCsv{
				{"A", "B"},
				{"1", "2"},
			},
			want1: false,
			s: SimpleCsv{
				{"A", "B"},
				{"1", "2"},
			},
			args: args{columnName: "A", newIndex: -1},
		},
		{
			name: "MoveColumnIndexBeyondEnd",
			want: SimpleCsv{
				{"A", "B"},
				{"1", "2"},
			},
			want1: false,
			s: SimpleCsv{
				{"A", "B"},
				{"1", "2"},
			},
			args: args{columnName: "A", newIndex: 2},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got1 := tt.s.MoveColumn(tt.args.columnName, tt.args.newIndex)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SimpleCsv.MoveColumn() got = %v, want %v", got, tt.want)
			}
			if got1 != tt.want1 {
				t.Errorf("SimpleCsv.MoveColumn() got1 = %v, want %v", got1, tt.want1)
			}
		})
	}
}

// The original csv is not modified, the results share no data with it, and
// the failure paths return an independent copy.

func TestShapeOpsResultsAreIndependent(t *testing.T) {
	want := SimpleCsv{
		{"A", "B", "C"},
		{"1", "2", "3"},
		{"4", "5", "6"},
	}
	s := SimpleCsv{
		{"A", "B", "C"},
		{"1", "2", "3"},
		{"4", "5", "6"},
	}

	got, ok := s.AddEmptyColumnAt("X", 1)
	if !ok {
		t.Fatalf("AddEmptyColumnAt() ok = false, want true")
	}
	got[0][0] = "CHANGED"
	got[1][0] = "CHANGED"
	if !reflect.DeepEqual(s, want) {
		t.Errorf("mutating AddEmptyColumnAt result changed source: %v", s)
	}

	values := []string{"x", "y"}
	got, ok = s.AddColumnByField("X", values)
	if !ok {
		t.Fatalf("AddColumnByField() ok = false, want true")
	}
	values[0] = "CHANGED"
	if got[1][3] != "x" {
		t.Errorf("AddColumnByField() aliases the values slice: %v", got[1])
	}
	got[1][3] = "CHANGED"
	got[0][0] = "CHANGED"
	if !reflect.DeepEqual(s, want) {
		t.Errorf("mutating AddColumnByField result changed source: %v", s)
	}

	got, ok = s.AddComputedColumn("X", func(row map[string]string) string {
		return row["A"] + row["B"]
	})
	if !ok {
		t.Fatalf("AddComputedColumn() ok = false, want true")
	}
	got[0][0] = "CHANGED"
	got[1][0] = "CHANGED"
	if !reflect.DeepEqual(s, want) {
		t.Errorf("mutating AddComputedColumn result changed source: %v", s)
	}

	got, ok = s.AddComputedColumn("X", func(row map[string]string) string {
		row["A"] = "MUTATED"
		return row["A"] + row["B"]
	})
	if !ok {
		t.Fatalf("AddComputedColumn() ok = false, want true")
	}
	if got[1][3] != "MUTATED2" || got[2][3] != "MUTATED5" {
		t.Errorf("AddComputedColumn() fn result = %v, %v, want MUTATED2, MUTATED5", got[1][3], got[2][3])
	}
	if !reflect.DeepEqual(s, want) {
		t.Errorf("mutating the row map inside AddComputedColumn changed source: %v", s)
	}

	got, ok = s.RenameHeaders(map[string]string{"A": "X"})
	if !ok {
		t.Fatalf("RenameHeaders() ok = false, want true")
	}
	got[0][0] = "CHANGED"
	if !reflect.DeepEqual(s, want) {
		t.Errorf("mutating RenameHeaders result changed source: %v", s)
	}

	got, ok = s.MoveColumn("A", 2)
	if !ok {
		t.Fatalf("MoveColumn() ok = false, want true")
	}
	got[0][0] = "CHANGED"
	got[1][0] = "CHANGED"
	if !reflect.DeepEqual(s, want) {
		t.Errorf("mutating MoveColumn result changed source: %v", s)
	}

	failed, ok := s.AddEmptyColumnAt("X", 9)
	if ok || !reflect.DeepEqual(failed, want) {
		t.Fatalf("AddEmptyColumnAt() = %v, %v, want unchanged copy, false", failed, ok)
	}
	failed[0][0] = "CHANGED"
	if !reflect.DeepEqual(s, want) {
		t.Errorf("mutating failed AddEmptyColumnAt result changed source: %v", s)
	}

	failed, ok = s.AddColumnByField("X", []string{"x"})
	if ok || !reflect.DeepEqual(failed, want) {
		t.Fatalf("AddColumnByField() = %v, %v, want unchanged copy, false", failed, ok)
	}
	failed[0][0] = "CHANGED"
	if !reflect.DeepEqual(s, want) {
		t.Errorf("mutating failed AddColumnByField result changed source: %v", s)
	}

	failed, ok = s.AddComputedColumn("A", func(row map[string]string) string {
		return "x"
	})
	if ok || !reflect.DeepEqual(failed, want) {
		t.Fatalf("AddComputedColumn() = %v, %v, want unchanged copy, false", failed, ok)
	}
	failed[0][0] = "CHANGED"
	if !reflect.DeepEqual(s, want) {
		t.Errorf("mutating failed AddComputedColumn result changed source: %v", s)
	}

	failed, ok = s.RenameHeaders(map[string]string{"No": "X"})
	if ok || !reflect.DeepEqual(failed, want) {
		t.Fatalf("RenameHeaders() = %v, %v, want unchanged copy, false", failed, ok)
	}
	failed[0][0] = "CHANGED"
	if !reflect.DeepEqual(s, want) {
		t.Errorf("mutating failed RenameHeaders result changed source: %v", s)
	}

	failed, ok = s.MoveColumn("No", 1)
	if ok || !reflect.DeepEqual(failed, want) {
		t.Fatalf("MoveColumn() = %v, %v, want unchanged copy, false", failed, ok)
	}
	failed[0][0] = "CHANGED"
	if !reflect.DeepEqual(s, want) {
		t.Errorf("mutating failed MoveColumn result changed source: %v", s)
	}
}
