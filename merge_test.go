package simplecsv

import (
	"reflect"
	"testing"
)

func TestSimpleCsv_MergeColumns(t *testing.T) {
	tests := []struct {
		name  string
		s     SimpleCsv
		other SimpleCsv
		want  SimpleCsv
		want1 bool
	}{
		{
			name: "MergeColumns",
			s: SimpleCsv{
				{"ID", "Name"},
				{"1", "Ana"},
				{"2", "Bob"},
			},
			other: SimpleCsv{
				{"Age", "City"},
				{"30", "Lisbon"},
				{"7", "Porto"},
			},
			want: SimpleCsv{
				{"ID", "Name", "Age", "City"},
				{"1", "Ana", "30", "Lisbon"},
				{"2", "Bob", "7", "Porto"},
			},
			want1: true,
		},
		{
			name: "MergeColumnsHeaderOnly",
			s: SimpleCsv{
				{"ID"},
			},
			other: SimpleCsv{
				{"Name"},
			},
			want: SimpleCsv{
				{"ID", "Name"},
			},
			want1: true,
		},
		{
			name: "MergeColumnsEmptyReceiver",
			s:    SimpleCsv{},
			other: SimpleCsv{
				{"Name"},
				{"Ana"},
			},
			want:  SimpleCsv{},
			want1: false,
		},
		{
			name: "MergeColumnsEmptyOther",
			s: SimpleCsv{
				{"ID"},
				{"1"},
			},
			other: SimpleCsv{},
			want: SimpleCsv{
				{"ID"},
				{"1"},
			},
			want1: false,
		},
		{
			name: "MergeColumnsRowCountMismatchReceiverLonger",
			s: SimpleCsv{
				{"ID", "Name"},
				{"1", "Ana"},
				{"2", "Bob"},
			},
			other: SimpleCsv{
				{"Age"},
				{"30"},
			},
			want: SimpleCsv{
				{"ID", "Name"},
				{"1", "Ana"},
				{"2", "Bob"},
			},
			want1: false,
		},
		{
			name: "MergeColumnsRowCountMismatchOtherLonger",
			s: SimpleCsv{
				{"ID"},
				{"1"},
			},
			other: SimpleCsv{
				{"Age", "City"},
				{"30", "Lisbon"},
				{"7", "Porto"},
			},
			want: SimpleCsv{
				{"ID"},
				{"1"},
			},
			want1: false,
		},
		{
			name: "MergeColumnsHeaderCollision",
			s: SimpleCsv{
				{"ID", "Name"},
				{"1", "Ana"},
			},
			other: SimpleCsv{
				{"Name", "Age"},
				{"Ana", "30"},
			},
			want: SimpleCsv{
				{"ID", "Name"},
				{"1", "Ana"},
			},
			want1: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got1 := tt.s.MergeColumns(tt.other)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SimpleCsv.MergeColumns() got = %v, want %v", got, tt.want)
			}
			if got1 != tt.want1 {
				t.Errorf("SimpleCsv.MergeColumns() got1 = %v, want %v", got1, tt.want1)
			}
		})
	}
}

func TestSimpleCsv_MergeColumnsDoesNotModifySources(t *testing.T) {
	s := SimpleCsv{
		{"ID", "Name"},
		{"1", "Ana"},
	}
	other := SimpleCsv{
		{"Age", "City"},
		{"30", "Lisbon"},
	}
	sCopy := SimpleCsv{
		{"ID", "Name"},
		{"1", "Ana"},
	}
	otherCopy := SimpleCsv{
		{"Age", "City"},
		{"30", "Lisbon"},
	}

	merged, ok := s.MergeColumns(other)
	if !ok {
		t.Fatalf("MergeColumns() ok = false, want true")
	}
	if !reflect.DeepEqual(s, sCopy) {
		t.Errorf("MergeColumns() modified the source csv: %v", s)
	}
	if !reflect.DeepEqual(other, otherCopy) {
		t.Errorf("MergeColumns() modified the other csv: %v", other)
	}

	merged[0][0] = "CHANGED"
	merged[0][3] = "CHANGED"
	merged[1][1] = "CHANGED"
	if !reflect.DeepEqual(s, sCopy) {
		t.Errorf("mutating the merged result changed the source csv: %v", s)
	}
	if !reflect.DeepEqual(other, otherCopy) {
		t.Errorf("mutating the merged result changed the other csv: %v", other)
	}

	failed, ok := s.MergeColumns(SimpleCsv{{"Age"}, {"30"}, {"40"}})
	if ok {
		t.Fatalf("MergeColumns() ok = true, want false for mismatched row counts")
	}
	if !reflect.DeepEqual(failed, sCopy) {
		t.Errorf("MergeColumns() = %v, want the unchanged csv %v", failed, sCopy)
	}
	failed[0][0] = "CHANGED"
	if !reflect.DeepEqual(s, sCopy) {
		t.Errorf("mutating failed MergeColumns result changed source: %v", s)
	}
}
