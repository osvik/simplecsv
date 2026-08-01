package simplecsv

// JoinByField returns a new csv with the inner join of s and other by the
// column fieldName, which must exist in both csvs. Only the rows whose join
// value exists in both csvs are in the result. If the same join value shows
// up more than once, all combinations of rows are in the result.
//
// Join values are compared exactly: case matters ("Ana" != "ana").
// Rows shorter than the join column position are treated as having an empty
// string in that cell, and cells beyond the header width are not in the
// result.
//
// The result headers are the headers of s followed by the headers of other
// excluding the join column. Non-join columns of other must not share names
// with columns of s; a collision is rejected so header names stay unique.
//
// If fieldName does not exist in one of the csvs, or if the result would have
// duplicate headers, it returns a copy of s and false. The source csvs are not
// modified and the result shares no rows with them.
func (s SimpleCsv) JoinByField(other SimpleCsv, fieldName string) (SimpleCsv, bool) {
	return s.join(other, fieldName, fieldName, false)
}

// LeftJoinByField is like JoinByField, but the rows of s without a match in
// other are also in the result, with empty strings in the columns of other.
func (s SimpleCsv) LeftJoinByField(other SimpleCsv, fieldName string) (SimpleCsv, bool) {
	return s.join(other, fieldName, fieldName, true)
}

// Join returns a new csv with the inner join of s and other by the column
// leftField of s and the column rightField of other, which may have different
// names. Only the rows whose join value exists in both csvs are in the
// result. If the same join value shows up more than once, all combinations
// of rows are in the result.
//
// Join values are compared exactly: case matters ("Ana" != "ana").
// Rows shorter than the join column position are treated as having an empty
// string in that cell, and cells beyond the header width are not in the
// result.
//
// The result headers are the headers of s followed by the headers of other
// excluding the join column rightField (the left join column is kept). Non-join
// columns of other must not share names with columns of s; a collision is
// rejected so header names stay unique.
//
// If leftField or rightField does not exist in its csv, or if the result
// would have duplicate headers, it returns a copy of s and false. The source
// csvs are not modified and the result shares no rows with them. When
// leftField and rightField have the same name, Join is equivalent to
// JoinByField.
func (s SimpleCsv) Join(other SimpleCsv, leftField, rightField string) (SimpleCsv, bool) {
	return s.join(other, leftField, rightField, false)
}

// LeftJoin is like Join, but the rows of s without a match in other are also
// in the result, with empty strings in the columns of other.
func (s SimpleCsv) LeftJoin(other SimpleCsv, leftField, rightField string) (SimpleCsv, bool) {
	return s.join(other, leftField, rightField, true)
}

// join joins s and other by the column leftField of s and the column
// rightField of other. If keepUnmatched is true, the rows of s without a
// match in other are kept, with empty strings in the columns of other.
func (s SimpleCsv) join(other SimpleCsv, leftField, rightField string, keepUnmatched bool) (SimpleCsv, bool) {
	sPosition := s.GetHeaderPosition(leftField)
	otherPosition := other.GetHeaderPosition(rightField)
	if sPosition == -1 || otherPosition == -1 {
		return s.fail()
	}

	headers := joinHeaders(s[0], other[0], otherPosition)
	if hasDuplicateHeaders(headers) {
		return s.fail()
	}

	// Index the rows of other by join value once, so each row of s is
	// matched without scanning other again.
	otherIndex := make(map[string][]int)
	for i := 1; i < len(other); i++ {
		key := joinCell(other[i], otherPosition)
		otherIndex[key] = append(otherIndex[key], i)
	}

	joined := SimpleCsv{headers}
	for i := 1; i < len(s); i++ {
		matches := otherIndex[joinCell(s[i], sPosition)]
		if len(matches) == 0 && keepUnmatched {
			joined = append(joined, joinRow(s[i], nil, len(s[0]), len(other[0]), otherPosition))
		}
		for _, j := range matches {
			joined = append(joined, joinRow(s[i], other[j], len(s[0]), len(other[0]), otherPosition))
		}
	}
	return joined, true
}

// joinHeaders returns the headers of a join: the headers of left followed by
// the headers of right excluding the join column at rightPosition.
func joinHeaders(left, right []string, rightPosition int) []string {
	headers := make([]string, 0, len(left)+len(right)-1)
	headers = append(headers, left...)
	for k, header := range right {
		if k != rightPosition {
			headers = append(headers, header)
		}
	}
	return headers
}

// joinRow builds a joined row with the leftLen first cells of left and one
// cell per right column, excluding the join column at rightPosition. Missing
// cells in ragged rows are empty strings. A nil right produces an all empty
// right side (left join without match).
func joinRow(left, right []string, leftLen, rightLen, rightPosition int) []string {
	row := make([]string, 0, leftLen+rightLen-1)
	for k := 0; k < leftLen; k++ {
		row = append(row, joinCell(left, k))
	}
	for k := 0; k < rightLen; k++ {
		if k != rightPosition {
			row = append(row, joinCell(right, k))
		}
	}
	return row
}

// joinCell returns the cell at position in a row, or an empty string if the
// row is shorter than position (ragged row).
func joinCell(row []string, position int) string {
	if position < len(row) {
		return row[position]
	}
	return ""
}
