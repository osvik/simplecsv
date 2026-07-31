package simplecsv

import (
	"reflect"
	"testing"
)

func Test_countIndexesInSlices(t *testing.T) {
	type args struct {
		indexes [][]int
	}
	tests := []struct {
		name string
		args args
		want map[int]int
	}{
		{name: "A",
			want: map[int]int{1: 1, 2: 1, 3: 1, 4: 1, 5: 1, 6: 1, 7: 1, 8: 1},
			args: args{indexes: [][]int{
				{2, 4, 6, 8},
				{1, 3, 5, 7},
			}},
		},
		{name: "B",
			want: map[int]int{1: 2, 2: 1, 3: 1, 4: 1, 5: 1, 6: 1, 7: 1, 8: 3},
			args: args{indexes: [][]int{
				{2, 4, 6, 8},
				{1, 3, 5, 7, 8},
				{1, 8},
			}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := countIndexesInSlices(tt.args.indexes); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("countIndexesInSlices() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_showsMoreThanTimes(t *testing.T) {
	type args struct {
		valuesMap map[int]int
		min       int
	}
	tests := []struct {
		name string
		args args
		want []int
	}{
		{name: "ShowMoreThanTimes1",
			want: []int{2, 4},
			args: args{
				valuesMap: map[int]int{1: 1, 2: 2, 3: 1, 4: 3},
				min:       2},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := showsMoreThanTimes(tt.args.valuesMap, tt.args.min); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("showsMoreThanTimes() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestOrIndex(t *testing.T) {
	type args struct {
		indexes [][]int
	}
	tests := []struct {
		name string
		args args
		want []int
	}{
		{name: "OrIndex1",
			want: []int{1, 2, 3, 4, 5, 6},
			args: args{
				indexes: [][]int{
					{2, 4, 6},
					{1, 3, 5},
				},
			},
		},
		{name: "Duplicates inside one index are unioned once",
			want: []int{5, 6},
			args: args{
				indexes: [][]int{
					{5, 5},
					{6},
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := OrIndex(tt.args.indexes...); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("OrIndex() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestOrIndexDeterministic(t *testing.T) {
	a := []int{9, 5, 1, 3}
	b := []int{2, 9, 7, 1}
	want := []int{1, 2, 3, 5, 7, 9}
	for i := 0; i < 100; i++ {
		if got := OrIndex(a, b); !reflect.DeepEqual(got, want) {
			t.Fatalf("OrIndex() = %v, want %v on every call", got, want)
		}
	}
}

func TestAndIndex(t *testing.T) {
	type args struct {
		indexes [][]int
	}
	tests := []struct {
		name string
		args args
		want []int
	}{
		{name: "OrIndex1",
			want: []int{6},
			args: args{
				indexes: [][]int{
					{2, 4, 6},
					{1, 6, 5},
					{1, 6, 3},
				},
			},
		},
		{name: "AndIndex2",
			want: []int{3, 6},
			args: args{
				indexes: [][]int{
					{6, 1, 3},
					{3, 6, 5},
					{6, 3},
				},
			},
		},
		{name: "Duplicates inside one index do not satisfy AND",
			want: []int{},
			args: args{
				indexes: [][]int{
					{5, 5},
					{6},
				},
			},
		},
		{name: "Three duplicates in one index do not satisfy AND",
			want: []int{},
			args: args{
				indexes: [][]int{
					{1, 1, 1},
					{2},
				},
			},
		},
		{name: "Duplicates inside an index that is part of the intersection",
			want: []int{2},
			args: args{
				indexes: [][]int{
					{2, 2, 3},
					{2, 4},
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := AndIndex(tt.args.indexes...); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("AndIndex() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIndexFunctionsWithFewerThanTwoOperands(t *testing.T) {
	if got := OrIndex(); !reflect.DeepEqual(got, []int{}) {
		t.Errorf("OrIndex() = %v, want []", got)
	}
	if got := OrIndex([]int{3, 1, 3}); !reflect.DeepEqual(got, []int{1, 3}) {
		t.Errorf("OrIndex(single operand) = %v, want [1 3]", got)
	}
	if got := AndIndex(); !reflect.DeepEqual(got, []int{}) {
		t.Errorf("AndIndex() = %v, want []", got)
	}
	if got := AndIndex([]int{3, 1, 3}); !reflect.DeepEqual(got, []int{1, 3}) {
		t.Errorf("AndIndex(single operand) = %v, want [1 3]", got)
	}
}

func TestNotIndex(t *testing.T) {
	type args struct {
		index []int
		min   int
		max   int
	}
	tests := []struct {
		name string
		args args
		want []int
	}{
		{name: "NotInIndex1",
			want: []int{2, 4, 6},
			args: args{
				index: []int{1, 3, 5, 7},
				min:   1,
				max:   7,
			},
		},
		{name: "NotInIndex2",
			want: []int{0, 2, 4, 6},
			args: args{
				index: []int{1, 3, 5, 7},
				min:   0,
				max:   7,
			},
		},
		{name: "NotInIndex3",
			want: []int{},
			args: args{
				index: []int{1, 2, 3},
				min:   1,
				max:   3,
			},
		},
		{name: "Out-of-range indexes are ignored",
			want: []int{2, 4, 6},
			args: args{
				index: []int{-1, 1, 3, 5, 7, 8},
				min:   1,
				max:   7,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NotIndex(tt.args.index, tt.args.min, tt.args.max); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("NotIndex() = %v, want %v", got, tt.want)
			}
		})
	}
}
