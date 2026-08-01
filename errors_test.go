package simplecsv

import (
	"reflect"
	"strings"
	"testing"
)

// assertErr checks an E-variant error: want "" means success, otherwise the
// error must be non-nil, contain want and be prefixed with "simplecsv:".
func assertErr(t *testing.T, err error, want string) {
	t.Helper()
	if want == "" {
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		return
	}
	if err == nil {
		t.Fatalf("want error containing %q, got nil", want)
	}
	if !strings.Contains(err.Error(), want) {
		t.Errorf("error = %q, want it to contain %q", err.Error(), want)
	}
	if !strings.HasPrefix(err.Error(), "simplecsv:") {
		t.Errorf("error %q must be prefixed with \"simplecsv:\"", err.Error())
	}
}

func TestSimpleCsv_JoinE(t *testing.T) {
	tests := []struct {
		name       string
		s          SimpleCsv
		other      SimpleCsv
		leftField  string
		rightField string
		want       SimpleCsv
		wantErr    string
	}{
		{
			name: "JoinEInnerJoinDifferentKeyNames",
			s: SimpleCsv{
				{"id", "name"},
				{"1", "Ann"},
				{"2", "Ban"},
			},
			other: SimpleCsv{
				{"customer_id", "amount"},
				{"1", "10"},
				{"3", "30"},
			},
			leftField:  "id",
			rightField: "customer_id",
			want: SimpleCsv{
				{"id", "name", "amount"},
				{"1", "Ann", "10"},
			},
			wantErr: "",
		},
		{
			name: "JoinEEmptyLeft",
			s:    SimpleCsv{},
			other: SimpleCsv{
				{"customer_id", "amount"},
				{"1", "10"},
			},
			leftField:  "id",
			rightField: "customer_id",
			want:       SimpleCsv{},
			wantErr:    "left csv is empty",
		},
		{
			name: "JoinEEmptyRight",
			s: SimpleCsv{
				{"id", "name"},
				{"1", "Ann"},
			},
			other:     SimpleCsv{},
			leftField: "id",
			want: SimpleCsv{
				{"id", "name"},
				{"1", "Ann"},
			},
			wantErr: "right csv is empty",
		},
		{
			name: "JoinEMissingLeftField",
			s: SimpleCsv{
				{"id", "name"},
				{"1", "Ann"},
			},
			other: SimpleCsv{
				{"customer_id", "amount"},
				{"1", "10"},
			},
			leftField:  "book",
			rightField: "customer_id",
			want: SimpleCsv{
				{"id", "name"},
				{"1", "Ann"},
			},
			wantErr: `key field "book" not found in the left csv`,
		},
		{
			name: "JoinEMissingRightField",
			s: SimpleCsv{
				{"id", "name"},
				{"1", "Ann"},
			},
			other: SimpleCsv{
				{"customer_id", "amount"},
				{"1", "10"},
			},
			leftField:  "id",
			rightField: "book",
			want: SimpleCsv{
				{"id", "name"},
				{"1", "Ann"},
			},
			wantErr: `key field "book" not found in the right csv`,
		},
		{
			name: "JoinEHeaderCollision",
			s: SimpleCsv{
				{"id", "name"},
				{"1", "Ann"},
			},
			other: SimpleCsv{
				{"customer_id", "name"},
				{"1", "Ana"},
			},
			leftField:  "id",
			rightField: "customer_id",
			want: SimpleCsv{
				{"id", "name"},
				{"1", "Ann"},
			},
			wantErr: `right columns "name" collide with left columns`,
		},
		{
			name: "JoinEMultiColumnCollision",
			s: SimpleCsv{
				{"id", "name", "city"},
				{"1", "Ann", "Lisbon"},
			},
			other: SimpleCsv{
				{"customer_id", "name", "city"},
				{"1", "Ana", "Porto"},
			},
			leftField:  "id",
			rightField: "customer_id",
			want: SimpleCsv{
				{"id", "name", "city"},
				{"1", "Ann", "Lisbon"},
			},
			wantErr: `right columns "name, city" collide with left columns`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.s.JoinE(tt.other, tt.leftField, tt.rightField)
			assertErr(t, err, tt.wantErr)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SimpleCsv.JoinE() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSimpleCsv_LeftJoinE(t *testing.T) {
	tests := []struct {
		name       string
		s          SimpleCsv
		other      SimpleCsv
		leftField  string
		rightField string
		want       SimpleCsv
		wantErr    string
	}{
		{
			name: "LeftJoinEKeepsUnmatched",
			s: SimpleCsv{
				{"id", "name"},
				{"1", "Ann"},
				{"2", "Ban"},
			},
			other: SimpleCsv{
				{"customer_id", "amount"},
				{"1", "10"},
			},
			leftField:  "id",
			rightField: "customer_id",
			want: SimpleCsv{
				{"id", "name", "amount"},
				{"1", "Ann", "10"},
				{"2", "Ban", ""},
			},
			wantErr: "",
		},
		{
			name: "LeftJoinEEmptyRight",
			s: SimpleCsv{
				{"id", "name"},
				{"1", "Ann"},
			},
			other:     SimpleCsv{},
			leftField: "id",
			want: SimpleCsv{
				{"id", "name"},
				{"1", "Ann"},
			},
			wantErr: "right csv is empty",
		},
		{
			name: "LeftJoinEMissingLeftField",
			s: SimpleCsv{
				{"id", "name"},
				{"1", "Ann"},
			},
			other: SimpleCsv{
				{"customer_id", "amount"},
				{"1", "10"},
			},
			leftField:  "book",
			rightField: "customer_id",
			want: SimpleCsv{
				{"id", "name"},
				{"1", "Ann"},
			},
			wantErr: `key field "book" not found in the left csv`,
		},
		{
			name: "LeftJoinEHeaderCollision",
			s: SimpleCsv{
				{"id", "name"},
				{"1", "Ann"},
			},
			other: SimpleCsv{
				{"customer_id", "name"},
				{"1", "Ana"},
			},
			leftField:  "id",
			rightField: "customer_id",
			want: SimpleCsv{
				{"id", "name"},
				{"1", "Ann"},
			},
			wantErr: `right columns "name" collide with left columns`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.s.LeftJoinE(tt.other, tt.leftField, tt.rightField)
			assertErr(t, err, tt.wantErr)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SimpleCsv.LeftJoinE() got = %v, want %v", got, tt.want)
			}
		})
	}
}

// JoinE and LeftJoinE return the same csvs as Join and LeftJoin, and error
// nil-ness matches the bool.
func TestJoinEEquivalentToJoin(t *testing.T) {
	people := SimpleCsv{
		{"id", "name"},
		{"1", "Ann"},
		{"2", "Ban"},
	}
	orders := SimpleCsv{
		{"customer_id", "amount"},
		{"1", "10"},
	}
	otherOrders := SimpleCsv{
		{"customer_id", "amount", "id"},
		{"1", "10", "x"},
	}
	book := SimpleCsv{
		{"book", "name"},
		{"1", "Ana"},
	}

	tests := []struct {
		name       string
		other      SimpleCsv
		leftField  string
		rightField string
	}{
		{name: "JoinEHappy", other: orders, leftField: "id", rightField: "customer_id"},
		{name: "JoinEMissingField", other: book, leftField: "id", rightField: "customer_id"},
		{name: "JoinECollision", other: otherOrders, leftField: "id", rightField: "customer_id"},
		{name: "JoinEEmpty", other: SimpleCsv{}, leftField: "id", rightField: "customer_id"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			joinedBool, ok := people.Join(tt.other, tt.leftField, tt.rightField)
			joinedErr, err := people.JoinE(tt.other, tt.leftField, tt.rightField)
			if err == nil != ok {
				t.Errorf("JoinE() err = %v, Join() ok = %v, want the same", err, ok)
			}
			if !reflect.DeepEqual(joinedErr, joinedBool) {
				t.Errorf("JoinE() = %v, want %v (same as Join)", joinedErr, joinedBool)
			}
		})
	}
	for _, tt := range tests {
		t.Run("Left"+tt.name, func(t *testing.T) {
			joinedBool, ok := people.LeftJoin(tt.other, tt.leftField, tt.rightField)
			joinedErr, err := people.LeftJoinE(tt.other, tt.leftField, tt.rightField)
			if err == nil != ok {
				t.Errorf("LeftJoinE() err = %v, LeftJoin() ok = %v, want the same", err, ok)
			}
			if !reflect.DeepEqual(joinedErr, joinedBool) {
				t.Errorf("LeftJoinE() = %v, want %v (same as LeftJoin)", joinedErr, joinedBool)
			}
		})
	}
}

func TestSimpleCsv_GroupByE(t *testing.T) {
	base := SimpleCsv{
		{"Country", "Amount"},
		{"PT", "10"},
		{"ES", "5"},
	}
	tests := []struct {
		name    string
		s       SimpleCsv
		keys    []string
		aggs    []Agg
		want    SimpleCsv
		wantErr string
	}{
		{
			name: "GroupByEHappy",
			s: SimpleCsv{
				{"Country", "Amount"},
				{"PT", "10"},
				{"ES", "5"},
				{"PT", "20"},
			},
			keys: []string{"Country"},
			aggs: []Agg{
				{Field: "Amount", Op: AggSum, As: "total"},
				{Op: AggCount, As: "n"},
			},
			want: SimpleCsv{
				{"Country", "total", "n"},
				{"PT", "30", "2"},
				{"ES", "5", "1"},
			},
			wantErr: "",
		},
		{
			name:    "GroupByEEmptyCsv",
			s:       SimpleCsv{},
			keys:    []string{"Country"},
			aggs:    []Agg{{Op: AggCount, As: "n"}},
			want:    SimpleCsv{},
			wantErr: "csv is empty",
		},
		{
			name:    "GroupByENoKeys",
			s:       base,
			keys:    []string{},
			aggs:    []Agg{{Op: AggCount, As: "n"}},
			want:    base,
			wantErr: "at least one key field is required",
		},
		{
			name:    "GroupByENoAggs",
			s:       base,
			keys:    []string{"Country"},
			aggs:    []Agg{},
			want:    base,
			wantErr: "at least one aggregation is required",
		},
		{
			name:    "GroupByEDuplicateKey",
			s:       base,
			keys:    []string{"Country", "Country"},
			aggs:    []Agg{{Op: AggCount, As: "n"}},
			want:    base,
			wantErr: `key field "Country" appears more than once`,
		},
		{
			name:    "GroupByEMissingKey",
			s:       base,
			keys:    []string{"Book"},
			aggs:    []Agg{{Op: AggCount, As: "n"}},
			want:    base,
			wantErr: `key field "Book" not found in the csv`,
		},
		{
			name:    "GroupByEEmptyAs",
			s:       base,
			keys:    []string{"Country"},
			aggs:    []Agg{{Op: AggCount, As: ""}},
			want:    base,
			wantErr: "aggregation 0 has an empty As name",
		},
		{
			name: "GroupByEInvalidOp",
			s:    base,
			keys: []string{"Country"},
			aggs: []Agg{
				{Field: "Amount", Op: AggOp(42), As: "x"},
			},
			want:    base,
			wantErr: "aggregation 0 has an invalid operation",
		},
		{
			name: "GroupByEDuplicateAs",
			s:    base,
			keys: []string{"Country"},
			aggs: []Agg{
				{Op: AggCount, As: "n"},
				{Op: AggCount, As: "n"},
			},
			want:    base,
			wantErr: `aggregation 1 As name "n" duplicates another key or aggregation`,
		},
		{
			name: "GroupByEAsCollidesWithKey",
			s:    base,
			keys: []string{"Country"},
			aggs: []Agg{
				{Op: AggCount, As: "Country"},
			},
			want:    base,
			wantErr: `aggregation 0 As name "Country" duplicates another key or aggregation`,
		},
		{
			name: "GroupByEMissingAggField",
			s:    base,
			keys: []string{"Country"},
			aggs: []Agg{
				{Field: "Book", Op: AggSum, As: "total"},
			},
			want:    base,
			wantErr: `aggregation 0 field "Book" not found in the csv`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.s.GroupByE(tt.keys, tt.aggs)
			assertErr(t, err, tt.wantErr)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SimpleCsv.GroupByE() got = %v, want %v", got, tt.want)
			}
		})
	}
}

// GroupByE returns the same csvs as GroupBy, and error nil-ness matches the
// bool.
func TestGroupByEEquivalentToGroupBy(t *testing.T) {
	s := SimpleCsv{
		{"Country", "Amount"},
		{"PT", "10"},
		{"ES", "5"},
		{"PT", "20"},
	}
	tests := []struct {
		name string
		keys []string
		aggs []Agg
	}{
		{
			name: "GroupByEHappy",
			keys: []string{"Country"},
			aggs: []Agg{{Field: "Amount", Op: AggSum, As: "total"}},
		},
		{name: "GroupByENoKeys", keys: []string{}, aggs: []Agg{{Op: AggCount, As: "n"}}},
		{name: "GroupByEMissingKey", keys: []string{"Book"}, aggs: []Agg{{Op: AggCount, As: "n"}}},
		{name: "GroupByEDuplicateAs", keys: []string{"Country"}, aggs: []Agg{{Op: AggCount, As: "n"}, {Op: AggCount, As: "n"}}},
		{name: "GroupByEMissingField", keys: []string{"Country"}, aggs: []Agg{{Field: "Book", Op: AggSum, As: "x"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			groupedBool, ok := s.GroupBy(tt.keys, tt.aggs)
			groupedErr, err := s.GroupByE(tt.keys, tt.aggs)
			if err == nil != ok {
				t.Errorf("GroupByE() err = %v, GroupBy() ok = %v, want the same", err, ok)
			}
			if !reflect.DeepEqual(groupedErr, groupedBool) {
				t.Errorf("GroupByE() = %v, want %v (same as GroupBy)", groupedErr, groupedBool)
			}
		})
	}
}

func TestConcatE(t *testing.T) {
	tests := []struct {
		name    string
		csvs    []SimpleCsv
		want    SimpleCsv
		wantErr string
	}{
		{
			name: "ConcatEHappy",
			csvs: []SimpleCsv{
				{
					{"Ann", "Ban"},
					{"Moo", "foo"},
				},
				{
					{"Ann", "Ban"},
					{"Ah", "Eh"},
				},
			},
			want: SimpleCsv{
				{"Ann", "Ban"},
				{"Moo", "foo"},
				{"Ah", "Eh"},
			},
			wantErr: "",
		},
		{
			name: "ConcatEEmptySkipped",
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
			want: SimpleCsv{
				{"Ann", "Ban"},
				{"Moo", "foo"},
				{"Ah", "Eh"},
			},
			wantErr: "",
		},
		{
			name:    "ConcatENoArgs",
			csvs:    []SimpleCsv{},
			want:    nil,
			wantErr: "no csv with a header row",
		},
		{
			name:    "ConcatEAllEmpty",
			csvs:    []SimpleCsv{{}, {}},
			want:    nil,
			wantErr: "no csv with a header row",
		},
		{
			name: "ConcatEHeaderMismatch",
			csvs: []SimpleCsv{
				{
					{"Ann", "Ban"},
					{"Moo", "foo"},
				},
				{
					{"Ann", "Ban", "Cid"},
					{"Ah", "Eh", "Ih"},
				},
			},
			want:    nil,
			wantErr: "csv at position 1 has different headers than the first csv",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ConcatE(tt.csvs...)
			assertErr(t, err, tt.wantErr)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ConcatE() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestConcatByNameE(t *testing.T) {
	tests := []struct {
		name    string
		csvs    []SimpleCsv
		want    SimpleCsv
		wantErr string
	}{
		{
			name: "ConcatByNameEHappyReordered",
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
			want: SimpleCsv{
				{"Ann", "Ban"},
				{"Moo", "foo"},
				{"Ah", "Eh"},
			},
			wantErr: "",
		},
		{
			name:    "ConcatByNameENoArgs",
			csvs:    []SimpleCsv{},
			want:    nil,
			wantErr: "no csv with a header row",
		},
		{
			name: "ConcatByNameEDuplicateHeadersFirst",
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
			want:    nil,
			wantErr: "csv at position 0 has duplicate header names",
		},
		{
			name: "ConcatByNameEDuplicateHeadersLater",
			csvs: []SimpleCsv{
				{
					{"Ann", "Ban"},
					{"Moo", "foo"},
				},
				{},
				{
					{"Ann", "Ann"},
					{"Ah", "Eh"},
				},
			},
			want:    nil,
			wantErr: "csv at position 2 has duplicate header names",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ConcatByNameE(tt.csvs...)
			assertErr(t, err, tt.wantErr)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ConcatByNameE() got = %v, want %v", got, tt.want)
			}
		})
	}
}

// ConcatE and ConcatByNameE return the same csvs as Concat and
// ConcatByName, and error nil-ness matches the bool.
func TestConcatEEquivalentToConcat(t *testing.T) {
	day1 := SimpleCsv{
		{"A", "B"},
		{"1", "2"},
	}
	day2 := SimpleCsv{
		{"A", "B"},
		{"3", "4"},
	}
	day3 := SimpleCsv{
		{"A", "C"},
		{"5", "6"},
	}

	tests := []struct {
		name string
		csvs []SimpleCsv
	}{
		{name: "ConcatEHappy", csvs: []SimpleCsv{day1, day2}},
		{name: "ConcatEEmpty", csvs: []SimpleCsv{{}, {}}},
		{name: "ConcatEMismatch", csvs: []SimpleCsv{day1, day3}},
	}
	for _, tt := range tests {
		t.Run("Concat"+tt.name, func(t *testing.T) {
			concatBool, ok := Concat(tt.csvs...)
			concatErr, err := ConcatE(tt.csvs...)
			if err == nil != ok {
				t.Errorf("ConcatE() err = %v, Concat() ok = %v, want the same", err, ok)
			}
			if !reflect.DeepEqual(concatErr, concatBool) {
				t.Errorf("ConcatE() = %v, want %v (same as Concat)", concatErr, concatBool)
			}
		})
		t.Run("ConcatByName"+tt.name, func(t *testing.T) {
			concatBool, ok := ConcatByName(tt.csvs...)
			concatErr, err := ConcatByNameE(tt.csvs...)
			if err == nil != ok {
				t.Errorf("ConcatByNameE() err = %v, ConcatByName() ok = %v, want the same", err, ok)
			}
			if !reflect.DeepEqual(concatErr, concatBool) {
				t.Errorf("ConcatByNameE() = %v, want %v (same as ConcatByName)", concatErr, concatBool)
			}
		})
	}
}

// The csv returned together with an error is an independent copy: mutating
// it never changes the source.
func TestEFailureCopiesAreIndependent(t *testing.T) {
	source := SimpleCsv{
		{"id", "name"},
		{"1", "Ann"},
	}
	other := SimpleCsv{
		{"customer_id", "amount"},
		{"1", "10"},
	}
	want := SimpleCsv{
		{"id", "name"},
		{"1", "Ann"},
	}

	failedJoin, err := source.JoinE(other, "book", "customer_id")
	assertErr(t, err, "not found")
	if !reflect.DeepEqual(failedJoin, want) {
		t.Fatalf("JoinE() = %v, want copy %v", failedJoin, want)
	}
	failedJoin[0][0] = "CHANGED"
	failedJoin[1][1] = "CHANGED"
	if !reflect.DeepEqual(source, want) {
		t.Errorf("mutating failed JoinE result changed source: %v", source)
	}

	failedGroup, err := source.GroupByE([]string{"book"}, []Agg{{Op: AggCount, As: "n"}})
	assertErr(t, err, "not found")
	if !reflect.DeepEqual(failedGroup, want) {
		t.Fatalf("GroupByE() = %v, want copy %v", failedGroup, want)
	}
	failedGroup[0][0] = "CHANGED"
	failedGroup[1][1] = "CHANGED"
	if !reflect.DeepEqual(source, want) {
		t.Errorf("mutating failed GroupByE result changed source: %v", source)
	}
}
