package simplecsv

import (
	"reflect"
	"testing"
)

func TestSetCellRejectsDuplicateHeader(t *testing.T) {
	s := SimpleCsv{{"A", "B"}, {"1", "2"}}
	want := SimpleCsv{{"A", "B"}, {"1", "2"}}
	got, ok := s.SetCell(0, 0, "B")
	if ok {
		t.Fatalf("SetCell() ok = true, want false for duplicate header")
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("SetCell() = %v, want %v", got, want)
	}
	got[0][0] = "CHANGED"
	if s[0][0] != "A" {
		t.Errorf("mutating failed SetCell result changed source: %v", s)
	}

	got, ok = s.SetCell(0, 0, "C")
	if !ok {
		t.Fatalf("SetCell() ok = false, want true for unique header")
	}
	if got[0][0] != "C" || got[0][1] != "B" {
		t.Errorf("SetCell() header = %v, want [C B]", got[0])
	}
}

func TestSetRowRejectsDuplicateHeader(t *testing.T) {
	s := SimpleCsv{{"A", "B"}, {"1", "2"}}
	got, ok := s.SetRow(0, []string{"X", "X"})
	if ok {
		t.Fatalf("SetRow() ok = true, want false for duplicate header")
	}
	if !reflect.DeepEqual(got, s) {
		t.Errorf("SetRow() = %v, want unchanged", got)
	}

	got, ok = s.SetRowFromMap(0, map[string]string{"A": "B", "B": "B"})
	if ok {
		t.Fatalf("SetRowFromMap() ok = true, want false for duplicate header")
	}

	got, ok = s.UpdateRowCellsFromMap(0, map[string]string{"A": "B"})
	if ok {
		t.Fatalf("UpdateRowCellsFromMap() ok = true, want false for duplicate header")
	}
	if s[0][0] != "A" {
		t.Errorf("source mutated: %v", s)
	}
}

func TestDeleteRow0RejectsDuplicatePromotedHeader(t *testing.T) {
	s := SimpleCsv{{"A", "B"}, {"dup", "dup"}, {"1", "2"}}
	got, ok := s.DeleteRow(0)
	if ok {
		t.Fatalf("DeleteRow(0) ok = true, want false when promoted row has duplicates")
	}
	if !reflect.DeepEqual(got, s) {
		t.Errorf("DeleteRow(0) = %v, want unchanged", got)
	}

	unique := SimpleCsv{{"A", "B"}, {"C", "D"}, {"1", "2"}}
	got, ok = unique.DeleteRow(0)
	if !ok {
		t.Fatalf("DeleteRow(0) ok = false, want true when promoted headers are unique")
	}
	want := SimpleCsv{{"C", "D"}, {"1", "2"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("DeleteRow(0) = %v, want %v", got, want)
	}
}

func TestFailurePathsDoNotAliasReceiver(t *testing.T) {
	type caseFn struct {
		name string
		call func(s SimpleCsv) SimpleCsv
	}
	cases := []caseFn{
		{"SetCell", func(s SimpleCsv) SimpleCsv { r, _ := s.SetCell(9, 1, "x"); return r }},
		{"SetCellByField", func(s SimpleCsv) SimpleCsv { r, _ := s.SetCellByField("No", 1, "x"); return r }},
		{"AddRow", func(s SimpleCsv) SimpleCsv { r, _ := s.AddRow([]string{"only"}); return r }},
		{"SetRow", func(s SimpleCsv) SimpleCsv { r, _ := s.SetRow(9, []string{"a", "b"}); return r }},
		{"DeleteRow", func(s SimpleCsv) SimpleCsv { r, _ := s.DeleteRow(9); return r }},
		{"AddEmptyColumn", func(s SimpleCsv) SimpleCsv { r, _ := s.AddEmptyColumn("A"); return r }},
		{"RemoveColumn", func(s SimpleCsv) SimpleCsv { r, _ := s.RemoveColumn(9); return r }},
		{"RenameHeader", func(s SimpleCsv) SimpleCsv { r, _ := s.RenameHeader("No", "X"); return r }},
		{"SortByColumn", func(s SimpleCsv) SimpleCsv { r, _ := s.SortByColumn(9, true); return r }},
		{"SortByField", func(s SimpleCsv) SimpleCsv { r, _ := s.SortByField("No", true); return r }},
		{"OnlyThisRows", func(s SimpleCsv) SimpleCsv { r, _ := s.OnlyThisRows([]int{9}, true); return r }},
		{"OnlyThisFields", func(s SimpleCsv) SimpleCsv { r, _ := s.OnlyThisFields([]string{}); return r }},
		{"JoinByField", func(s SimpleCsv) SimpleCsv {
			r, _ := s.JoinByField(SimpleCsv{{"ID", "X"}, {"1", "x"}}, "No")
			return r
		}},
		{"JoinOn", func(s SimpleCsv) SimpleCsv {
			r, _ := s.JoinOn(SimpleCsv{{"ID", "X"}, {"1", "x"}}, []string{"No"}, []string{"ID"})
			return r
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := SimpleCsv{{"A", "B"}, {"1", "2"}}
			want := SimpleCsv{{"A", "B"}, {"1", "2"}}
			failed := tc.call(s)
			if len(failed) == 0 {
				t.Fatalf("failed result empty")
			}
			failed[0][0] = "CHANGED"
			if len(failed) > 1 {
				failed[1][0] = "CHANGED"
			}
			if !reflect.DeepEqual(s, want) {
				t.Errorf("mutating failed %s result changed source: %v", tc.name, s)
			}
		})
	}
}
