package simplecsv

import "strings"

// FilterByField returns a new csv with the header row and the data rows
// where pred(value) returns true for the value of the named column. The
// predicate is called once per data row, in csv order, and never with the
// header cell. The original csv is not modified and the result shares no
// data with it. If the csv is empty or the field name does not exist, it
// returns a copy of the csv and false.
func (s SimpleCsv) FilterByField(name string, pred func(value string) bool) (SimpleCsv, bool) {
	columnPosition := s.GetHeaderPosition(name)
	if columnPosition == -1 || len(s) == 0 {
		return s.fail()
	}
	newCsv := SimpleCsv{copyRow(s[0])}
	for i := 1; i < len(s); i++ {
		if columnPosition < len(s[i]) && pred(s[i][columnPosition]) {
			newCsv = append(newCsv, copyRow(s[i]))
		}
	}
	return newCsv, true
}

// Where returns a new csv with the header row and the data rows where the
// named column is exactly equal to value. The comparison is case-sensitive:
// "Active" does not match "active". The header cell is never matched. The
// original csv is not modified and the result shares no data with it. If
// the csv is empty or the field name does not exist, it returns a copy of
// the csv and false.
func (s SimpleCsv) Where(name, value string) (SimpleCsv, bool) {
	columnPosition := s.GetHeaderPosition(name)
	if columnPosition == -1 || len(s) == 0 {
		return s.fail()
	}
	newCsv := SimpleCsv{copyRow(s[0])}
	for i := 1; i < len(s); i++ {
		if columnPosition < len(s[i]) && s[i][columnPosition] == value {
			newCsv = append(newCsv, copyRow(s[i]))
		}
	}
	return newCsv, true
}

// WhereFold is like Where but the comparison is case-insensitive
// (strings.EqualFold): "Active", "active" and "ACTIVE" all match. The
// header cell is never matched. The original csv is not modified and the
// result shares no data with it. If the csv is empty or the field name
// does not exist, it returns a copy of the csv and false.
func (s SimpleCsv) WhereFold(name, value string) (SimpleCsv, bool) {
	columnPosition := s.GetHeaderPosition(name)
	if columnPosition == -1 || len(s) == 0 {
		return s.fail()
	}
	newCsv := SimpleCsv{copyRow(s[0])}
	for i := 1; i < len(s); i++ {
		if columnPosition < len(s[i]) && strings.EqualFold(s[i][columnPosition], value) {
			newCsv = append(newCsv, copyRow(s[i]))
		}
	}
	return newCsv, true
}
