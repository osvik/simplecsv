package simplecsv

import (
	"reflect"
	"testing"
)

// Methods that return a SimpleCsv never modify the receiver; the returned
// csv shares no mutable state with the receiver. Getters return copies.

func TestDeleteRowDoesNotModifyReceiver(t *testing.T) {
	orig := SimpleCsv{{"A"}, {"1"}, {"2"}, {"3"}}
	want := SimpleCsv{{"A"}, {"1"}, {"2"}, {"3"}}

	deleted, ok := orig.DeleteRow(1)
	if !ok {
		t.Fatalf("DeleteRow() ok = false, want true")
	}
	if !reflect.DeepEqual(orig, want) {
		t.Errorf("DeleteRow() modified the receiver: orig = %v, want %v", orig, want)
	}
	wantDeleted := SimpleCsv{{"A"}, {"2"}, {"3"}}
	if !reflect.DeepEqual(deleted, wantDeleted) {
		t.Errorf("DeleteRow() = %v, want %v", deleted, wantDeleted)
	}
}

func TestWritersDoNotModifyReceiver(t *testing.T) {
	orig := SimpleCsv{{"A", "B"}, {"1", "2"}}
	want := SimpleCsv{{"A", "B"}, {"1", "2"}}

	orig.SetCell(0, 1, "x")
	orig.SetCellByField("A", 1, "x")
	orig.SetRow(1, []string{"x", "y"})
	orig.AddRow([]string{"x", "y"})
	orig.DeleteRow(1)
	orig.RenameHeader("A", "x")
	orig.AddEmptyColumn("C")
	orig.RemoveColumn(0)

	if !reflect.DeepEqual(orig, want) {
		t.Errorf("write methods modified the receiver: orig = %v, want %v", orig, want)
	}
}

func TestSetCellOnSortedCopyDoesNotChangeSource(t *testing.T) {
	orig := SimpleCsv{{"b"}, {"a"}, {"c"}}
	want := SimpleCsv{{"b"}, {"a"}, {"c"}}

	sorted, ok := orig.SortByColumn(0, true)
	if !ok {
		t.Fatalf("SortByColumn() ok = false, want true")
	}
	sorted, _ = sorted.SetCell(0, 0, "ZZZ")
	if sorted[0][0] != "ZZZ" {
		t.Errorf("SetCell() did not change the sorted copy: %v", sorted)
	}
	if !reflect.DeepEqual(orig, want) {
		t.Errorf("SetCell() on a sorted copy changed the source: orig = %v, want %v", orig, want)
	}
}

func TestSetCellOnFilteredCopyDoesNotChangeSource(t *testing.T) {
	orig := SimpleCsv{{"Name", "Age"}, {"Ana", "30"}, {"Bob", "7"}}
	want := SimpleCsv{{"Name", "Age"}, {"Ana", "30"}, {"Bob", "7"}}

	filtered := orig.FilterRows(func(row []string) bool { return row[1] != "7" }, true)
	filtered, _ = filtered.SetCell(1, 1, "99")
	if filtered[1][1] != "99" {
		t.Errorf("SetCell() did not change the filtered copy: %v", filtered)
	}
	if !reflect.DeepEqual(orig, want) {
		t.Errorf("SetCell() on a filtered copy changed the source: orig = %v, want %v", orig, want)
	}
}

func TestSetCellOnOnlyThisRowsCopyDoesNotChangeSource(t *testing.T) {
	orig := SimpleCsv{{"A", "B"}, {"1", "2"}, {"3", "4"}}
	want := SimpleCsv{{"A", "B"}, {"1", "2"}, {"3", "4"}}

	only, ok := orig.OnlyThisRows([]int{2}, true)
	if !ok {
		t.Fatalf("OnlyThisRows() ok = false, want true")
	}
	only, _ = only.SetCell(0, 1, "ZZZ")
	if only[1][0] != "ZZZ" {
		t.Errorf("SetCell() did not change the OnlyThisRows copy: %v", only)
	}
	if !reflect.DeepEqual(orig, want) {
		t.Errorf("SetCell() on an OnlyThisRows copy changed the source: orig = %v, want %v", orig, want)
	}
}

func TestGetRowReturnsCopy(t *testing.T) {
	s := SimpleCsv{{"A", "B"}, {"1", "2"}}
	want := SimpleCsv{{"A", "B"}, {"1", "2"}}

	row, ok := s.GetRow(1)
	if !ok {
		t.Fatalf("GetRow() ok = false, want true")
	}
	row[0] = "CHANGED"
	if !reflect.DeepEqual(s, want) {
		t.Errorf("mutating the GetRow() result changed the csv: %v", s)
	}
}

func TestGetHeadersReturnsCopy(t *testing.T) {
	s := SimpleCsv{{"A", "B"}, {"1", "2"}}
	want := SimpleCsv{{"A", "B"}, {"1", "2"}}

	headers := s.GetHeaders()
	headers[0] = "CHANGED"
	if !reflect.DeepEqual(s, want) {
		t.Errorf("mutating the GetHeaders() result changed the csv: %v", s)
	}
}

func TestAddRowDoesNotShareBackingArray(t *testing.T) {
	base := make(SimpleCsv, 1, 4)
	base[0] = []string{"A", "B"}

	s1, _ := base.AddRow([]string{"1", "2"})
	s2, _ := base.AddRow([]string{"3", "4"})
	if s1[1][0] != "1" {
		t.Errorf("AddRow() result was overwritten by a later AddRow(): s1 = %v", s1)
	}
	if s2[1][0] != "3" {
		t.Errorf("AddRow() = %v, want row [3 4]", s2)
	}
	if len(base) != 1 {
		t.Errorf("AddRow() modified the receiver: base = %v", base)
	}
}
