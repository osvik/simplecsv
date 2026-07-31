package simplecsv

// AddEmptyColumn adds an empty column at the end of the csv and returns a
// new csv. The original csv is not modified. columnName must not already
// exist as a header.
func (s SimpleCsv) AddEmptyColumn(columnName string) (SimpleCsv, bool) {
	if len(s) == 0 || s.GetHeaderPosition(columnName) != -1 {
		return s.fail()
	}

	newCsv := make(SimpleCsv, len(s))
	for i, row := range s {
		newRow := make([]string, len(row)+1)
		copy(newRow, row)
		if i == 0 {
			newRow[len(row)] = columnName
		}
		newCsv[i] = newRow
	}
	return newCsv, true
}

// RemoveColumn removes the column in position X and returns a new csv.
// The original csv is not modified
func (s SimpleCsv) RemoveColumn(columnPosition int) (SimpleCsv, bool) {
	if len(s) == 0 || columnPosition < 0 || columnPosition >= len(s[0]) {
		return s.fail()
	}

	newCsv := make(SimpleCsv, len(s))
	for i, row := range s {
		if columnPosition < len(row) {
			newRow := make([]string, 0, len(row)-1)
			newRow = append(newRow, row[:columnPosition]...)
			newRow = append(newRow, row[columnPosition+1:]...)
			newCsv[i] = newRow
		} else {
			newCsv[i] = copyRow(row)
		}
	}
	return newCsv, true
}

// RemoveColumnByName removes column by name
func (s SimpleCsv) RemoveColumnByName(columnName string) (SimpleCsv, bool) {
	var removed bool
	columnPosition := s.GetHeaderPosition(columnName)
	s, removed = s.RemoveColumn(columnPosition)
	return s, removed
}
