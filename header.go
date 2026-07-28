package simplecsv

// GetHeaders returns a copy of the headers as a slice
// If the csv is empty it returns an empty slice
func (s SimpleCsv) GetHeaders() []string {
	if len(s) == 0 {
		return []string{}
	}
	return copyRow(s[0])
}

// GetHeader returns the header name in a position
// Returns false as the second value if it does not exist
func (s SimpleCsv) GetHeader(columnPosition int) (string, bool) {
	headers := s.GetHeaders()
	if columnPosition >= 0 && columnPosition < len(headers) {
		return headers[columnPosition], true
	}
	return "", false
}

// GetHeaderPosition returns the header position,
// returns -1 if it does not exist
func (s SimpleCsv) GetHeaderPosition(columnName string) int {
	headers := s.GetHeaders()
	for k, v := range headers {
		if v == columnName {
			return k
		}
	}
	return -1
}

// headerIndex returns a map from header name to position, to avoid a linear
// scan per lookup. If a header name is duplicated, the first position wins,
// matching GetHeaderPosition
func (s SimpleCsv) headerIndex() map[string]int {
	index := make(map[string]int)
	if len(s) == 0 {
		return index
	}
	for k, v := range s[0] {
		if _, exists := index[v]; !exists {
			index[v] = k
		}
	}
	return index
}

// RenameHeader renames the header and returns a new csv
// Returns the second value as false if it did't found the oldHeader
// The original csv is not modified
func (s SimpleCsv) RenameHeader(oldHeader string, newHeader string) (SimpleCsv, bool) {
	headerPosition := s.GetHeaderPosition(oldHeader)
	if headerPosition >= 0 && headerPosition < len(s[0]) {
		newCsv := copyRows(s)
		newCsv[0] = copyRow(s[0])
		newCsv[0][headerPosition] = newHeader
		return newCsv, true
	}
	return s, false

}
