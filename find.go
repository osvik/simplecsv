package simplecsv

import (
	"regexp"
	"strings"
)

// findInColumn returns the row numbers where word matches the column values,
// starting at row startRow. If ignoreCase is true, case does not matter.
func (s SimpleCsv) findInColumn(columnPosition int, word string, startRow int, ignoreCase bool) []int {
	results := []int{}
	if !ignoreCase {
		for i := startRow; i < len(s); i++ {
			if columnPosition < len(s[i]) && s[i][columnPosition] == word {
				results = append(results, i)
			}
		}
		return results
	}
	for i := startRow; i < len(s); i++ {
		if columnPosition < len(s[i]) && strings.EqualFold(s[i][columnPosition], word) {
			results = append(results, i)
		}
	}
	return results
}

// FindInColumn returns a slice with the rownumbers where the "word" is in the  columnPosition
// If the column is not valid it returns an empty slice and a second false value
// The search includes row 0 (the header row), unlike FindInField.
// Case does not matter: Foo = foo = FOO.
func (s SimpleCsv) FindInColumn(columnPosition int, word string) ([]int, bool) {
	if len(s) == 0 || columnPosition < 0 || columnPosition >= len(s[0]) {
		return []int{}, false
	}
	return s.findInColumn(columnPosition, word, 0, true), true
}

// FindInField returns a slice with the rownumbers where the "word" is in the column name
// If the column is not valid it returns an empty slice and a second false value
// It never includes the header row in the search result.
// Case does not matter: Foo = foo = FOO.
func (s SimpleCsv) FindInField(columnName string, word string) ([]int, bool) {
	columnPosition := s.GetHeaderPosition(columnName)
	if columnPosition == -1 {
		return []int{}, false
	}
	return s.findInColumn(columnPosition, word, 1, true), true
}

// FindInColumnCaseSensitive is like FindInColumn but case matters: Foo != foo.
// The search includes row 0 (the header row), unlike FindInFieldCaseSensitive.
func (s SimpleCsv) FindInColumnCaseSensitive(columnPosition int, word string) ([]int, bool) {
	if len(s) == 0 || columnPosition < 0 || columnPosition >= len(s[0]) {
		return []int{}, false
	}
	return s.findInColumn(columnPosition, word, 0, false), true
}

// FindInFieldCaseSensitive is like FindInField but case matters: Foo != foo.
func (s SimpleCsv) FindInFieldCaseSensitive(columnName string, word string) ([]int, bool) {
	columnPosition := s.GetHeaderPosition(columnName)
	if columnPosition == -1 {
		return []int{}, false
	}
	return s.findInColumn(columnPosition, word, 1, false), true
}

// matchInColumn returns the row numbers where the compiled regular expression
// matches the column values, starting at row startRow.
func (s SimpleCsv) matchInColumn(columnPosition int, r *regexp.Regexp, startRow int) []int {
	results := []int{}
	for i := startRow; i < len(s); i++ {
		if columnPosition < len(s[i]) && r.MatchString(s[i][columnPosition]) {
			results = append(results, i)
		}
	}
	return results
}

// MatchInColumn returns a slice with the rownumbers where the regular expression applies in the  columnPosition
// If the column or regular expression are not valid it returns an empty slice and a second false value
// The search includes row 0 (the header row), unlike MatchInField.
func (s SimpleCsv) MatchInColumn(columnPosition int, regularexpression string) ([]int, bool) {
	r, err := regexp.Compile(regularexpression)
	if err != nil {
		return []int{}, false
	}
	if len(s) == 0 || columnPosition < 0 || columnPosition >= len(s[0]) {
		return []int{}, false
	}
	return s.matchInColumn(columnPosition, r, 0), true
}

// MatchInField returns a slice with the rownumbers where the regular expression applies in the column name
// It never includes the header row in the search result.
func (s SimpleCsv) MatchInField(columnName string, regularexpression string) ([]int, bool) {
	columnPosition := s.GetHeaderPosition(columnName)
	if columnPosition == -1 {
		return []int{}, false
	}
	r, err := regexp.Compile(regularexpression)
	if err != nil {
		return []int{}, false
	}
	return s.matchInColumn(columnPosition, r, 1), true
}
