package simplecsv

import (
	"strconv"
	"strings"
)

// Unique returns a new csv with the same header row and only the first
// occurrence of each full data row (all columns), in csv order. The original
// csv is not modified and the result shares no data with it. An empty csv or
// a csv with only the header row is returned as an independent copy.
func (s SimpleCsv) Unique() SimpleCsv {
	if len(s) <= 1 {
		return copyRows(s)
	}
	seen := make(map[string]struct{}, len(s)-1)
	newCsv := SimpleCsv{copyRow(s[0])}
	for i := 1; i < len(s); i++ {
		key := encodeKey(s[i]...)
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		newCsv = append(newCsv, copyRow(s[i]))
	}
	return newCsv
}

// UniqueByFields returns a new csv with the same header row and, for each
// key built from the values of the named columns, only the first data row
// with that key is kept, in csv order. The original csv is not modified and
// the result shares no data with it. If the csv is empty, no fields are
// given, or a field name does not exist as a header, it returns a copy of
// the csv and false.
func (s SimpleCsv) UniqueByFields(fields ...string) (SimpleCsv, bool) {
	if len(s) == 0 || len(fields) == 0 {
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
	if len(s) == 1 {
		return copyRows(s), true
	}
	seen := make(map[string]struct{}, len(s)-1)
	newCsv := SimpleCsv{copyRow(s[0])}
	for i := 1; i < len(s); i++ {
		parts := make([]string, len(positions))
		for j, position := range positions {
			parts[j] = s[i][position]
		}
		key := encodeKey(parts...)
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		newCsv = append(newCsv, copyRow(s[i]))
	}
	return newCsv, true
}

// encodeKey builds a collision-free key from parts: every part is prefixed
// with its byte length, so values containing separators can never merge
// into the same key.
func encodeKey(parts ...string) string {
	var builder strings.Builder
	for _, part := range parts {
		builder.WriteString(strconv.Itoa(len(part)))
		builder.WriteByte(':')
		builder.WriteString(part)
	}
	return builder.String()
}
