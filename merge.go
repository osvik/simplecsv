package simplecsv

// MergeColumns returns a new csv with the columns of other placed side by
// side with the columns of s: the result header row is the header row of s
// followed by the header row of other, and each result data row is the data
// row of s followed by the data row of other in the same position. Both
// csvs must have the same number of rows (header included) and no header
// name of other may collide with a header name of s, so header names stay
// unique. Padding is not allowed: row counts must match exactly. The
// original csvs are not modified and the result shares no data with them.
// If s or other is empty, their row counts differ, or the result would have
// duplicate headers, it returns a copy of s and false.
func (s SimpleCsv) MergeColumns(other SimpleCsv) (SimpleCsv, bool) {
	if len(s) == 0 || len(other) == 0 || len(s) != len(other) {
		return s.fail()
	}
	headers := make([]string, 0, len(s[0])+len(other[0]))
	headers = append(headers, s[0]...)
	headers = append(headers, other[0]...)
	if hasDuplicateHeaders(headers) {
		return s.fail()
	}
	newCsv := make(SimpleCsv, 0, len(s))
	for i := range s {
		row := make([]string, 0, len(s[i])+len(other[i]))
		row = append(row, s[i]...)
		row = append(row, other[i]...)
		newCsv = append(newCsv, row)
	}
	return newCsv, true
}
