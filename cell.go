package simplecsv

// GetCell Returns the value of a cell by position.
// If the cell does not exist, it returns the second value as false.
func (s SimpleCsv) GetCell(column int, row int) (string, bool) {
	if row >= 0 && row < len(s) && column >= 0 && column < len(s[row]) {
		return s[row][column], true
	}
	return "", false

}

// GetCellByField returns the value of a cell by column name.
// If the cell does not exist, it returns the second value as false.
func (s SimpleCsv) GetCellByField(columnName string, row int) (string, bool) {
	column := s.GetHeaderPosition(columnName)
	if column >= 0 && row >= 0 && row < len(s) && column < len(s[row]) {
		return s[row][column], true
	}
	return "", false
}

// SetCell changes the value of a cell and returns a new csv
// The original csv is not modified. Setting a header cell (row 0) that would
// produce duplicate header names is rejected.
func (s SimpleCsv) SetCell(column int, row int, value string) (SimpleCsv, bool) {
	if row >= 0 && row < len(s) && column >= 0 && column < len(s[row]) {
		newCsv := copyRows(s)
		newCsv[row][column] = value
		if row == 0 && hasDuplicateHeaders(newCsv[0]) {
			return s.fail()
		}
		return newCsv, true
	}
	return s.fail()
}

// SetCellByField changes the value of a cell with a specific column
func (s SimpleCsv) SetCellByField(columnName string, row int, value string) (SimpleCsv, bool) {
	columnPosition := s.GetHeaderPosition(columnName)
	if columnPosition == -1 {
		return s.fail()
	}
	return s.SetCell(columnPosition, row, value)
}
