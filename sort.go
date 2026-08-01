package simplecsv

import (
	"math"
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

// cellKey classifies a cell for sorting. Finite floats are numeric; parse
// failures and non-finite values (NaN, Inf) are text.
type cellKey struct {
	isNum bool
	f     float64
	s     string
}

func classifyCell(s string) cellKey {
	f, err := strconv.ParseFloat(s, 64)
	if err == nil && !math.IsNaN(f) && !math.IsInf(f, 0) {
		return cellKey{isNum: true, f: f, s: s}
	}
	return cellKey{isNum: false, s: s}
}

// cellLess compares two classified cells with a total order: finite numerics
// first (by float value), then non-numerics (by string).
func cellLess(a, b cellKey) bool {
	if a.isNum != b.isNum {
		return a.isNum
	}
	if a.isNum {
		return a.f < b.f
	}
	return a.s < b.s
}

// cellEqual reports whether two classified cells compare as equal: the same
// kind and the same float or string value.
func cellEqual(a, b cellKey) bool {
	if a.isNum != b.isNum {
		return false
	}
	if a.isNum {
		return a.f == b.f
	}
	return a.s == b.s
}

// sortRows sorts the rows by the column position. Rows shorter than
// columnPosition are compared as if the cell was an empty string.
func sortRows(rows SimpleCsv, columnPosition int, ascending bool) {
	cellAt := func(row []string) cellKey {
		a := ""
		if columnPosition < len(row) {
			a = row[columnPosition]
		}
		return classifyCell(a)
	}
	sort.SliceStable(rows, func(i, j int) bool {
		a, b := cellAt(rows[i]), cellAt(rows[j])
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
// Finite numbers are sorted numerically among themselves and appear before
// non-numeric values (including NaN and Inf), which are sorted as strings.
// The sort is stable. If the column position is not valid it returns a copy
// of the csv and false.
func (s SimpleCsv) SortByColumn(columnPosition int, ascending bool) (SimpleCsv, bool) {
	if len(s) == 0 || columnPosition < 0 || columnPosition >= len(s[0]) {
		return s.fail()
	}
	sorted := copyRows(s)
	sortRows(sorted, columnPosition, ascending)
	return sorted, true
}

// SortByField sorts the csv by the column with the name columnName and
// returns a new sorted csv. The header row stays at the top and the original
// csv is not modified, and later changes to the sorted csv do not affect it.
// Finite numbers are sorted numerically among themselves and appear before
// non-numeric values (including NaN and Inf), which are sorted as strings.
// The sort is stable. If the column name does not exist it returns a copy of
// the csv and false.
func (s SimpleCsv) SortByField(columnName string, ascending bool) (SimpleCsv, bool) {
	columnPosition := s.GetHeaderPosition(columnName)
	if columnPosition == -1 || len(s) == 0 {
		return s.fail()
	}
	sorted := make(SimpleCsv, 0, len(s))
	sorted = append(sorted, copyRow(s[0]))
	body := copyRows(s[1:])
	sortRows(body, columnPosition, ascending)
	sorted = append(sorted, body...)
	return sorted, true
}

// SortByFields sorts the csv by several columns, one level per field in
// order, and returns a new sorted csv. The header row stays at the top and
// the original csv is not modified, and later changes to the sorted csv do
// not affect it.
// A later field is only compared when every earlier field compares equal,
// like ORDER BY in SQL. Each field is sorted according to the corresponding
// bool in ascending: true for ascending, false for descending. If ascending
// is empty, every field is sorted ascending; otherwise its length must equal
// len(fields).
// Each field uses the same ordering as SortByField: finite numbers are
// sorted numerically among themselves and appear before non-numeric values
// (including NaN and Inf), which are sorted as strings. The sort is stable:
// data rows that compare equal on every field keep their csv order.
// ok is false if the csv is empty, no fields are given, a field name does
// not exist, or len(ascending) is neither 0 nor len(fields). On failure a
// copy of the csv is returned.
func (s SimpleCsv) SortByFields(fields []string, ascending []bool) (SimpleCsv, bool) {
	if len(s) == 0 || len(fields) == 0 {
		return s.fail()
	}
	if len(ascending) != 0 && len(ascending) != len(fields) {
		return s.fail()
	}
	positions := make([]int, len(fields))
	for i, field := range fields {
		position := s.GetHeaderPosition(field)
		if position == -1 {
			return s.fail()
		}
		positions[i] = position
	}
	cellAt := func(row []string, position int) cellKey {
		a := ""
		if position < len(row) {
			a = row[position]
		}
		return classifyCell(a)
	}
	sorted := make(SimpleCsv, 0, len(s))
	sorted = append(sorted, copyRow(s[0]))
	body := copyRows(s[1:])
	sort.SliceStable(body, func(i, j int) bool {
		for k, position := range positions {
			a, b := cellAt(body[i], position), cellAt(body[j], position)
			if cellEqual(a, b) {
				continue
			}
			if len(ascending) == 0 || ascending[k] {
				return cellLess(a, b)
			}
			return cellLess(b, a)
		}
		return false
	})
	sorted = append(sorted, body...)
	return sorted, true
}
