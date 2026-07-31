package simplecsv

// GetNumberRows returns the number of rows, including the header row
func (s SimpleCsv) GetNumberRows() int {
	return len(s)
}

// copyRow returns a copy of a row
func copyRow(row []string) []string {
	newRow := make([]string, len(row))
	copy(newRow, row)
	return newRow
}

// copyRows returns a new csv with a copy of each row of s,
// so the result shares no data with s
func copyRows(s SimpleCsv) SimpleCsv {
	newCsv := make(SimpleCsv, len(s))
	for i, row := range s {
		newCsv[i] = copyRow(row)
	}
	return newCsv
}

// fail returns an independent copy of s and false, so failure paths never
// alias the receiver.
func (s SimpleCsv) fail() (SimpleCsv, bool) {
	return copyRows(s), false
}

// GetRow returns a copy of the row rowNumber
// If rowNumber does not exist, it returns an empty slice and false
func (s SimpleCsv) GetRow(rowNumber int) ([]string, bool) {
	if rowNumber >= 0 && rowNumber < len(s) {
		return copyRow(s[rowNumber]), true
	}
	return []string{}, false
}

// GetRowAsMap returns the row as a map
// If the row does not exist, returns nil and false
// If the row is shorter than the headers, missing cells are empty strings
func (s SimpleCsv) GetRowAsMap(rowNumber int) (map[string]string, bool) {
	if rowNumber < 0 || rowNumber >= len(s) {
		return nil, false
	}

	RowAsMap := make(map[string]string)
	headers := s.GetHeaders()

	for k, v := range headers {
		if k < len(s[rowNumber]) {
			RowAsMap[v] = s[rowNumber][k]
		} else {
			RowAsMap[v] = ""
		}
	}
	return RowAsMap, true
}

// AddRow adds a row at the end of the csv and returns a new csv
// The row is copied, changes to the original slice don't affect the csv
// The original csv is not modified
func (s SimpleCsv) AddRow(rowValue []string) (SimpleCsv, bool) {
	if len(s) == 0 || len(rowValue) != len(s[0]) {
		return s.fail()
	}
	newCsv := append(copyRows(s), copyRow(rowValue))
	return newCsv, true
}

// AddRowFromMap adds map values to a row.
// Ignores keys with unexisting headers
// Fills blank where the key does not exists
func (s SimpleCsv) AddRowFromMap(rowValue map[string]string) (SimpleCsv, bool) {
	headers := s.GetHeaders()
	var added bool
	var newRow []string
	for _, v := range headers {
		value, _ := rowValue[v]
		newRow = append(newRow, value)
	}
	s, added = s.AddRow(newRow)
	return s, added
}

// SetRow updates a row in the csv and returns a new csv
// The row is copied, changes to the original slice don't affect the csv
// The original csv is not modified. Setting row 0 to a value with duplicate
// header names is rejected.
func (s SimpleCsv) SetRow(rowNumber int, rowValue []string) (SimpleCsv, bool) {
	if len(s) == 0 || len(rowValue) != len(s[0]) || rowNumber >= len(s) || rowNumber < 0 {
		return s.fail()
	}
	if rowNumber == 0 && hasDuplicateHeaders(rowValue) {
		return s.fail()
	}
	newCsv := copyRows(s)
	newCsv[rowNumber] = copyRow(rowValue)
	return newCsv, true
}

// SetRowFromMap replaces a row by the maps value
// Ignores keys with unexisting headers
// Fills blank where the key does not exists
func (s SimpleCsv) SetRowFromMap(rowNumber int, rowValue map[string]string) (SimpleCsv, bool) {
	headers := s.GetHeaders()
	var newRow []string
	var modified bool
	for _, v := range headers {
		value, _ := rowValue[v]
		newRow = append(newRow, value)
	}
	s, modified = s.SetRow(rowNumber, newRow)
	return s, modified
}

// UpdateRowCellsFromMap updates the cells whose column name is a key in the map
// and maintains the value of all the others.
// Ignores keys with unexisting headers.
// A key with an empty string value sets the cell to an empty string.
func (s SimpleCsv) UpdateRowCellsFromMap(rowNumber int, rowValue map[string]string) (SimpleCsv, bool) {
	headers := s.GetHeaders()
	positions := s.headerIndex()
	var newRow []string
	var modified bool
	for _, v := range headers {
		value, keyExists := rowValue[v]
		if keyExists {
			newRow = append(newRow, value)
			continue
		}
		oldValue := ""
		if column := positions[v]; rowNumber >= 0 && rowNumber < len(s) && column < len(s[rowNumber]) {
			oldValue = s[rowNumber][column]
		}
		newRow = append(newRow, oldValue)
	}
	s, modified = s.SetRow(rowNumber, newRow)
	return s, modified
}

// DeleteRow deletes the row and returns a new csv
// The original csv is not modified. Deleting row 0 is allowed only when the
// promoted row (if any) has unique header names.
func (s SimpleCsv) DeleteRow(rowNumber int) (SimpleCsv, bool) {
	if rowNumber >= 0 && rowNumber < len(s) {
		newCsv := make(SimpleCsv, 0, len(s)-1)
		for i, row := range s {
			if i != rowNumber {
				newCsv = append(newCsv, copyRow(row))
			}
		}
		if rowNumber == 0 && len(newCsv) > 0 && hasDuplicateHeaders(newCsv[0]) {
			return s.fail()
		}
		return newCsv, true
	}
	return s.fail()
}

// FilterRows returns a new csv with copies of the rows where predicate
// returns true. If header is true, the first row is kept as the header and is
// not filtered. The original csv is not modified. The predicate receives a
// copy of each row and cannot mutate the source.
func (s SimpleCsv) FilterRows(predicate func(row []string) bool, header bool) SimpleCsv {
	newCsv := SimpleCsv{}
	start := 0
	if header && len(s) > 0 {
		newCsv = append(newCsv, copyRow(s[0]))
		start = 1
	}
	for i := start; i < len(s); i++ {
		row := copyRow(s[i])
		if predicate(row) {
			newCsv = append(newCsv, row)
		}
	}
	return newCsv
}
