package simplecsv

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

// Error returning IO functions

func TestReadCsvFileE(t *testing.T) {
	s, err := ReadCsvFileE("testdata/small.csv")
	if err != nil {
		t.Fatalf("ReadCsvFileE() unexpected error = %v", err)
	}
	want := SimpleCsv{
		{"Nome", "Email", "Telefono"},
		{"Osvaldo", "osvaldo@test.com", "111"},
		{"Isabel", "isabel@test.com", "222"},
		{"Carlos", "carlos@test.com", "333"},
		{"Marisa", "marisa@test.com", "444"},
	}
	if !reflect.DeepEqual(s, want) {
		t.Errorf("ReadCsvFileE() = %v, want %v", s, want)
	}

	s, err = ReadCsvFileE("doesntexist.csv")
	if err == nil {
		t.Errorf("ReadCsvFileE() expected an error for a missing file")
	}
	if s != nil {
		t.Errorf("ReadCsvFileE() csv = %v, want nil", s)
	}
}

func TestWriteCsvFileE(t *testing.T) {
	s := SimpleCsv{{"A", "B"}, {"1", "2"}}
	path := filepath.Join(t.TempDir(), "write_e.csv")
	if err := s.WriteCsvFileE(path); err != nil {
		t.Errorf("WriteCsvFileE() unexpected error = %v", err)
	}
	got, err := ReadCsvFileE(path)
	if err != nil {
		t.Fatalf("ReadCsvFileE() after WriteCsvFileE: %v", err)
	}
	if !reflect.DeepEqual(got, s) {
		t.Errorf("round-trip after WriteCsvFileE() = %v, want %v", got, s)
	}
	if err := s.WriteCsvFileE("nonexistent-dir/file.csv"); err == nil {
		t.Errorf("WriteCsvFileE() expected an error for an invalid path")
	}
}

func TestReadCsvWriteToComma(t *testing.T) {
	input := "Nome;Email;Telefono\nOsvaldo;osvaldo@test.com;111\n"
	s, err := ReadCsv(strings.NewReader(input), ';')
	if err != nil {
		t.Fatalf("ReadCsv() unexpected error = %v", err)
	}
	want := SimpleCsv{{"Nome", "Email", "Telefono"}, {"Osvaldo", "osvaldo@test.com", "111"}}
	if !reflect.DeepEqual(s, want) {
		t.Fatalf("ReadCsv() = %v, want %v", s, want)
	}

	var buf bytes.Buffer
	if err := s.WriteTo(&buf, ';'); err != nil {
		t.Fatalf("WriteTo() unexpected error = %v", err)
	}
	if buf.String() != input {
		t.Errorf("WriteTo() = %q, want %q", buf.String(), input)
	}
}

func TestReadCsvParseError(t *testing.T) {
	_, err := ReadCsv(strings.NewReader("a,b\n\"unclosed\n"), ',')
	if err == nil {
		t.Errorf("ReadCsv() expected a parse error")
	}
}

func TestReadCsvRejectsDuplicateHeaders(t *testing.T) {
	_, err := ReadCsv(strings.NewReader("A,A\n1,2\n"), ',')
	if err == nil {
		t.Errorf("ReadCsv() expected an error for duplicate headers")
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "dup.csv")
	if werr := os.WriteFile(path, []byte("A,A\n1,2\n"), 0644); werr != nil {
		t.Fatalf("cannot write temp file: %v", werr)
	}
	if _, ok := ReadCsvFile(path); ok {
		t.Errorf("ReadCsvFile() ok = true, want false for duplicate headers")
	}
	if _, rerr := ReadCsvFileE(path); rerr == nil {
		t.Errorf("ReadCsvFileE() err = nil, want an error for duplicate headers")
	}
}

// Empty csv must not panic

func TestEmptyCsvDoesNotPanic(t *testing.T) {
	var s SimpleCsv

	if got := s.GetHeaders(); len(got) != 0 {
		t.Errorf("GetHeaders() = %v, want empty slice", got)
	}
	if _, ok := s.GetHeader(0); ok {
		t.Errorf("GetHeader() ok = true, want false")
	}
	if got := s.GetHeaderPosition("A"); got != -1 {
		t.Errorf("GetHeaderPosition() = %v, want -1", got)
	}
	if _, ok := s.GetCell(0, 0); ok {
		t.Errorf("GetCell() ok = true, want false")
	}
	if _, ok := s.GetCellByField("A", 0); ok {
		t.Errorf("GetCellByField() ok = true, want false")
	}
	if _, ok := s.SetCell(0, 0, "x"); ok {
		t.Errorf("SetCell() ok = true, want false")
	}
	if _, ok := s.AddRow([]string{}); ok {
		t.Errorf("AddRow() ok = true, want false")
	}
	if _, ok := s.SetRow(0, []string{}); ok {
		t.Errorf("SetRow() ok = true, want false")
	}
	if _, ok := s.GetRowAsMap(0); ok {
		t.Errorf("GetRowAsMap() ok = true, want false")
	}
	if _, ok := s.AddEmptyColumn("A"); ok {
		t.Errorf("AddEmptyColumn() ok = true, want false")
	}
	if _, ok := s.RemoveColumn(0); ok {
		t.Errorf("RemoveColumn() ok = true, want false")
	}
	if _, ok := s.FindInColumn(0, "x"); ok {
		t.Errorf("FindInColumn() ok = true, want false")
	}
	if _, ok := s.FindInField("A", "x"); ok {
		t.Errorf("FindInField() ok = true, want false")
	}
	if _, ok := s.MatchInColumn(0, "x"); ok {
		t.Errorf("MatchInColumn() ok = true, want false")
	}
	if _, ok := s.MatchInField("A", "x"); ok {
		t.Errorf("MatchInField() ok = true, want false")
	}
	if _, ok := s.MatchInColumnCaseSensitive(0, "x"); ok {
		t.Errorf("MatchInColumnCaseSensitive() ok = true, want false")
	}
	if _, ok := s.MatchInFieldCaseSensitive("A", "x"); ok {
		t.Errorf("MatchInFieldCaseSensitive() ok = true, want false")
	}
	if _, ok := s.RenameHeader("A", "B"); ok {
		t.Errorf("RenameHeader() ok = true, want false")
	}
	if _, ok := s.SortByColumn(0, true); ok {
		t.Errorf("SortByColumn() ok = true, want false")
	}
	if _, ok := s.SortByField("A", true); ok {
		t.Errorf("SortByField() ok = true, want false")
	}
}

// Ragged CSV files (rows with a different number of fields than the header
// row) are rejected on read: uniform row width is an invariant, like unique
// headers.

func TestReadCsvRejectsRagged(t *testing.T) {
	// A row with fewer fields than the header row.
	if _, err := ReadCsv(strings.NewReader("a,b,c\n1,2\n"), ','); err == nil {
		t.Errorf("ReadCsv() expected an error for a ragged csv (short row)")
	}
	// A row with more fields than the header row.
	if _, err := ReadCsv(strings.NewReader("a,b\n1,2,extra\n"), ','); err == nil {
		t.Errorf("ReadCsv() expected an error for a ragged csv (long row)")
	}

	// The same files read through the file wrappers are rejected too.
	dir := t.TempDir()
	short := filepath.Join(dir, "short.csv")
	if werr := os.WriteFile(short, []byte("a,b,c\n1,2\n"), 0644); werr != nil {
		t.Fatalf("cannot write temp file: %v", werr)
	}
	if _, ok := ReadCsvFile(short); ok {
		t.Errorf("ReadCsvFile() ok = true, want false for a ragged csv")
	}
	if _, rerr := ReadCsvFileE(short); rerr == nil {
		t.Errorf("ReadCsvFileE() err = nil, want an error for a ragged csv")
	}
}

// Negative row indexes must not panic

func TestNegativeIndexesDoNotPanic(t *testing.T) {
	s := SimpleCsv{{"A", "B"}, {"1", "2"}}
	if _, ok := s.GetCellByField("A", -1); ok {
		t.Errorf("GetCellByField() ok = true, want false for row -1")
	}
	if _, ok := s.SetCellByField("A", -1, "x"); ok {
		t.Errorf("SetCellByField() ok = true, want false for row -1")
	}
}

// UpdateRowCellsFromMap can set an empty string

func TestUpdateRowCellsFromMapEmptyString(t *testing.T) {
	s := SimpleCsv{{"A", "B"}, {"1", "2"}}
	s, ok := s.UpdateRowCellsFromMap(1, map[string]string{"B": ""})
	if !ok {
		t.Fatalf("UpdateRowCellsFromMap() ok = false, want true")
	}
	if s[1][0] != "1" || s[1][1] != "" {
		t.Errorf("UpdateRowCellsFromMap() row = %v, want [1 ]", s[1])
	}
}

// AddRow and SetRow copy the slice

func TestAddRowSetRowCopySlices(t *testing.T) {
	s := SimpleCsv{{"A", "B"}}

	rowToAdd := []string{"1", "2"}
	s, _ = s.AddRow(rowToAdd)
	rowToAdd[0] = "changed"
	if s[1][0] != "1" {
		t.Errorf("AddRow() aliases the caller slice, s[1][0] = %v, want 1", s[1][0])
	}

	rowToSet := []string{"3", "4"}
	s, _ = s.SetRow(1, rowToSet)
	rowToSet[0] = "changed"
	if s[1][0] != "3" {
		t.Errorf("SetRow() aliases the caller slice, s[1][0] = %v, want 3", s[1][0])
	}
}

// Sorting

func TestSortByField(t *testing.T) {
	s := SimpleCsv{
		{"Name", "Age"},
		{"Ana", "30"},
		{"Bob", "7"},
		{"Cid", "25"},
	}

	sorted, ok := s.SortByField("Age", true)
	if !ok {
		t.Fatalf("SortByField() ok = false, want true")
	}
	want := SimpleCsv{
		{"Name", "Age"},
		{"Bob", "7"},
		{"Cid", "25"},
		{"Ana", "30"},
	}
	if !reflect.DeepEqual(sorted, want) {
		t.Errorf("SortByField() = %v, want %v", sorted, want)
	}

	sortedDesc, ok := s.SortByField("Name", false)
	if !ok {
		t.Fatalf("SortByField() ok = false, want true")
	}
	wantDesc := SimpleCsv{
		{"Name", "Age"},
		{"Cid", "25"},
		{"Bob", "7"},
		{"Ana", "30"},
	}
	if !reflect.DeepEqual(sortedDesc, wantDesc) {
		t.Errorf("SortByField() = %v, want %v", sortedDesc, wantDesc)
	}

	// the original csv is not modified
	if s[1][0] != "Ana" {
		t.Errorf("SortByField() modified the original csv: %v", s)
	}

	if _, ok := s.SortByField("NoField", true); ok {
		t.Errorf("SortByField() ok = true, want false for a missing field")
	}
}

func TestSortByColumn(t *testing.T) {
	s := SimpleCsv{
		{"b", "20"},
		{"a", "3"},
		{"c", "100"},
	}
	sorted, ok := s.SortByColumn(1, true)
	if !ok {
		t.Fatalf("SortByColumn() ok = false, want true")
	}
	want := SimpleCsv{
		{"a", "3"},
		{"b", "20"},
		{"c", "100"},
	}
	if !reflect.DeepEqual(sorted, want) {
		t.Errorf("SortByColumn() = %v, want %v", sorted, want)
	}
	if _, ok := s.SortByColumn(5, true); ok {
		t.Errorf("SortByColumn() ok = true, want false for an invalid column")
	}
}

func TestSortByFieldMixedTypes(t *testing.T) {
	s := SimpleCsv{{"Value"}, {"9"}, {"10x"}, {"2"}}
	got, ok := s.SortByField("Value", true)
	if !ok {
		t.Fatalf("SortByField() ok = false, want true")
	}
	want := SimpleCsv{{"Value"}, {"2"}, {"9"}, {"10x"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("SortByField() mixed = %v, want %v", got, want)
	}

	s2 := SimpleCsv{{"Value"}, {"NaN"}, {"1"}, {"Inf"}, {"2"}, {"-Inf"}}
	got2, ok := s2.SortByField("Value", true)
	if !ok {
		t.Fatalf("SortByField() ok = false, want true")
	}
	// finite numerics first, then non-finite/text lexicographically
	want2 := SimpleCsv{{"Value"}, {"1"}, {"2"}, {"-Inf"}, {"Inf"}, {"NaN"}}
	if !reflect.DeepEqual(got2, want2) {
		t.Errorf("SortByField() non-finite = %v, want %v", got2, want2)
	}
}

func TestSortIndex(t *testing.T) {
	index := []int{5, 1, 3}
	got := SortIndex(index)
	if !reflect.DeepEqual(got, []int{1, 3, 5}) {
		t.Errorf("SortIndex() = %v, want [1 3 5]", got)
	}
	if !reflect.DeepEqual(index, []int{5, 1, 3}) {
		t.Errorf("SortIndex() modified the original index: %v", index)
	}
}

// FilterRows

func TestFilterRows(t *testing.T) {
	s := SimpleCsv{
		{"Name", "Age"},
		{"Ana", "30"},
		{"Bob", "7"},
		{"Cid", "25"},
	}
	filtered := s.FilterRows(func(row []string) bool {
		return row[1] != "7"
	}, true)
	want := SimpleCsv{
		{"Name", "Age"},
		{"Ana", "30"},
		{"Cid", "25"},
	}
	if !reflect.DeepEqual(filtered, want) {
		t.Errorf("FilterRows() = %v, want %v", filtered, want)
	}

	none := s.FilterRows(func(row []string) bool { return false }, true)
	if len(none) != 1 {
		t.Errorf("FilterRows() = %v, want only the header row", none)
	}
}

func TestFilterRowsPredicateCannotMutateSource(t *testing.T) {
	s := SimpleCsv{{"A"}, {"1"}, {"2"}}
	want := SimpleCsv{{"A"}, {"1"}, {"2"}}
	s.FilterRows(func(row []string) bool {
		row[0] = "changed"
		return false
	}, true)
	if !reflect.DeepEqual(s, want) {
		t.Errorf("rejecting predicate mutated source: %v", s)
	}
	got := s.FilterRows(func(row []string) bool {
		row[0] = "changed"
		return true
	}, true)
	if !reflect.DeepEqual(s, want) {
		t.Errorf("accepting predicate mutated source: %v", s)
	}
	if got[1][0] != "changed" {
		t.Errorf("FilterRows result cell = %q, want changed", got[1][0])
	}
}

// Case sensitive find

func TestFindCaseSensitive(t *testing.T) {
	s := SimpleCsv{
		{"Name", "Age"},
		{"Ana", "30"},
		{"ana", "7"},
	}

	got, ok := s.FindInFieldCaseSensitive("Name", "Ana")
	if !ok || !reflect.DeepEqual(got, []int{1}) {
		t.Errorf("FindInFieldCaseSensitive() = %v, %v, want [1], true", got, ok)
	}

	got, ok = s.FindInField("Name", "Ana")
	if !ok || !reflect.DeepEqual(got, []int{1, 2}) {
		t.Errorf("FindInField() = %v, %v, want [1 2], true", got, ok)
	}

	got, ok = s.FindInColumnCaseSensitive(0, "Ana")
	if !ok || !reflect.DeepEqual(got, []int{1}) {
		t.Errorf("FindInColumnCaseSensitive() = %v, %v, want [1], true", got, ok)
	}

	if _, ok := s.FindInFieldCaseSensitive("NoField", "Ana"); ok {
		t.Errorf("FindInFieldCaseSensitive() ok = true, want false for a missing field")
	}
	if _, ok := s.FindInColumnCaseSensitive(9, "Ana"); ok {
		t.Errorf("FindInColumnCaseSensitive() ok = true, want false for an invalid column")
	}
}

// Written files are atomically replaced (temp file + rename), are mode 0600
// (owner-readable only), and leave no temp file behind.

func TestWriteCsvFileCommaIsAtomicAndMode0600(t *testing.T) {
	dir := t.TempDir()
	dest := filepath.Join(dir, "out.csv")
	s := SimpleCsv{{"Name", "Age"}, {"Ana", "30"}, {"Bob", "7"}}

	if err := s.WriteCsvFileComma(dest, ','); err != nil {
		t.Fatalf("WriteCsvFileComma() unexpected error = %v", err)
	}

	info, err := os.Stat(dest)
	if err != nil {
		t.Fatalf("cannot stat destination: %v", err)
	}
	if runtime.GOOS != "windows" {
		if got := info.Mode().Perm(); got != 0600 {
			t.Errorf("destination mode = %o, want 0600", got)
		}
	}

	got, err := ReadCsvFileE(dest)
	if err != nil {
		t.Fatalf("ReadCsvFileE() unexpected error = %v", err)
	}
	if !reflect.DeepEqual(got, s) {
		t.Errorf("round-trip = %v, want %v", got, s)
	}

	// No temp file left behind in the destination directory.
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("cannot read destination dir: %v", err)
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".simplecsv-") {
			t.Errorf("leftover temp file: %s", e.Name())
		}
	}
}

// A failed write must not truncate or corrupt the destination, and must not
// leave a temp file behind.
//
// The failure is forced at the rename step in a deterministic, cross-platform
// way: the destination already exists as a non-empty directory, so os.Rename
// of a regular temp file onto it fails after the temp is created. The atomic
// write path then removes the temp and leaves the destination untouched; it
// never opens the destination for writing, so there is no truncation window.

func TestWriteCsvFileCommaPreservesDestinationOnFailure(t *testing.T) {
	dir := t.TempDir()
	dest := filepath.Join(dir, "out.csv")
	if err := os.Mkdir(dest, 0755); err != nil {
		t.Fatalf("cannot create destination dir: %v", err)
	}
	sentinel := filepath.Join(dest, "keep.csv")
	sentinelContent := []byte("keep\n")
	if err := os.WriteFile(sentinel, sentinelContent, 0644); err != nil {
		t.Fatalf("cannot seed sentinel: %v", err)
	}

	s := SimpleCsv{{"A", "B"}, {"1", "2"}}
	if err := s.WriteCsvFileComma(dest, ','); err == nil {
		t.Fatalf("WriteCsvFileComma() expected a rename error for a directory destination")
	}

	// The destination is still the same non-empty directory, sentinel intact.
	info, err := os.Stat(dest)
	if err != nil {
		t.Fatalf("cannot stat destination: %v", err)
	}
	if !info.IsDir() {
		t.Fatalf("destination was replaced, want the original directory preserved")
	}
	got, err := os.ReadFile(sentinel)
	if err != nil {
		t.Fatalf("cannot read sentinel: %v", err)
	}
	if !bytes.Equal(got, sentinelContent) {
		t.Errorf("sentinel changed = %q, want %q", got, sentinelContent)
	}

	// No temp file left behind in the destination's parent directory.
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("cannot read parent dir: %v", err)
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".simplecsv-") {
			t.Errorf("leftover temp file after failure: %s", e.Name())
		}
	}
}

// os.Rename replaces a symlink at the destination instead of following it, so
// a planted symlink cannot redirect the write into a different file. The
// symlink target is left untouched and the destination becomes a regular file.

func TestWriteCsvFileCommaReplacesSymlinkNotFollowed(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink semantics differ on windows")
	}
	dir := t.TempDir()
	target := filepath.Join(dir, "target.csv")
	link := filepath.Join(dir, "link.csv")

	targetContent := []byte("secret\n")
	if err := os.WriteFile(target, targetContent, 0600); err != nil {
		t.Fatalf("cannot seed target: %v", err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Fatalf("cannot create symlink: %v", err)
	}

	s := SimpleCsv{{"H"}, {"v"}}
	if err := s.WriteCsvFileComma(link, ','); err != nil {
		t.Fatalf("WriteCsvFileComma() unexpected error = %v", err)
	}

	// The destination is now a regular file, not a symlink.
	info, err := os.Lstat(link)
	if err != nil {
		t.Fatalf("cannot lstat destination: %v", err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		t.Errorf("destination is still a symlink, want a regular file")
	}
	got, err := os.ReadFile(link)
	if err != nil {
		t.Fatalf("cannot read destination: %v", err)
	}
	if want := "H\nv\n"; string(got) != want {
		t.Errorf("destination = %q, want %q", got, want)
	}

	// The symlink target was not followed: it still holds the original secret.
	orig, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("cannot read target: %v", err)
	}
	if !bytes.Equal(orig, targetContent) {
		t.Errorf("symlink target changed = %q, want %q", orig, targetContent)
	}
}
