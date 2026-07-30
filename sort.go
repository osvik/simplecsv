package simplecsv

import (
	"sort"
	"strconv"
)

// SortIndex returns a sorted copy of an index in ascending order
func SortIndex(index []int) []int {
	sorted := make([]int, len(index))
	copy(sorted, index)
	sort.Ints(sorted)
	return sorted
}

// cellLess compares two cell values. If both values are numbers they are
// compared as numbers, otherwise they are compared as strings.
func cellLess(a, b string) bool {
	fa, errA := strconv.ParseFloat(a, 64)
	fb, errB := strconv.ParseFloat(b, 64)
	if errA == nil && errB == nil {
		return fa < fb
	}
	return a < b
}

// sortRows sorts the rows by the column position. Rows shorter than
// columnPosition are compared as if the cell was an empty string.
func sortRows(rows SimpleCsv, columnPosition int, ascending bool) {
	sort.SliceStable(rows, func(i, j int) bool {
		a, b := "", ""
		if columnPosition < len(rows[i]) {
			a = rows[i][columnPosition]
		}
		if columnPosition < len(rows[j]) {
			b = rows[j][columnPosition]
		}
		if ascending {
			return cellLess(a, b)
		}
		return cellLess(b, a)
	})
}

// SortByColumn sorts all the rows of the csv by the column in columnPosition
// and returns a new sorted csv. The original csv is not modified, and later
// changes to the sorted csv do not affect it.
// All rows are sorted, including the header row (row 0), unlike SortByField.
// Numbers are sorted numerically, other values as strings. The sort is stable.
// If the column position is not valid it returns the csv unchanged and false.
func (s SimpleCsv) SortByColumn(columnPosition int, ascending bool) (SimpleCsv, bool) {
	if len(s) == 0 || columnPosition < 0 || columnPosition >= len(s[0]) {
		return s, false
	}
	sorted := copyRows(s)
	sortRows(sorted, columnPosition, ascending)
	return sorted, true
}

// SortByField sorts the csv by the column with the name columnName and
// returns a new sorted csv. The header row stays at the top and the original
// csv is not modified, and later changes to the sorted csv do not affect it.
// Numbers are sorted numerically, other values as strings. The sort is stable.
// If the column name does not exist it returns the csv unchanged and false.
func (s SimpleCsv) SortByField(columnName string, ascending bool) (SimpleCsv, bool) {
	columnPosition := s.GetHeaderPosition(columnName)
	if columnPosition == -1 || len(s) == 0 {
		return s, false
	}
	sorted := make(SimpleCsv, 0, len(s))
	sorted = append(sorted, copyRow(s[0]))
	body := copyRows(s[1:])
	sortRows(body, columnPosition, ascending)
	sorted = append(sorted, body...)
	return sorted, true
}
