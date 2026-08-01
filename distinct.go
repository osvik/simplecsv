package simplecsv

import "strconv"

// Distinct returns the distinct values of the data cells of the column
// with the header name field, in order of first appearance. The header
// cell in row 0 is never included, and the returned slice is a copy:
// changes to it don't affect the csv. If the csv is empty or the field
// name does not exist, it returns an empty slice and false. A csv with
// only the header row returns an empty slice and true.
func (s SimpleCsv) Distinct(field string) ([]string, bool) {
	columnPosition := s.GetHeaderPosition(field)
	if columnPosition == -1 || len(s) == 0 {
		return []string{}, false
	}
	seen := make(map[string]struct{})
	values := make([]string, 0, len(s)-1)
	for i := 1; i < len(s); i++ {
		value := s[i][columnPosition]
		if _, exists := seen[value]; exists {
			continue
		}
		seen[value] = struct{}{}
		values = append(values, value)
	}
	return values, true
}

// ValueCounts returns a new csv with the fixed headers value and count:
// one row per distinct value of the data cells of the column with the
// header name field, in order of first appearance, with the number of
// data rows that have that value as a decimal string. The header cell in
// row 0 is never counted. The original csv is not modified and the result
// shares no data with it. If the csv is empty or the field name does not
// exist, it returns a copy of the csv and false. A csv with only the
// header row yields a csv with just the value,count headers and true.
func (s SimpleCsv) ValueCounts(field string) (SimpleCsv, bool) {
	columnPosition := s.GetHeaderPosition(field)
	if columnPosition == -1 || len(s) == 0 {
		return s.fail()
	}
	counts := make(map[string]int)
	var order []string
	for i := 1; i < len(s); i++ {
		value := s[i][columnPosition]
		if _, exists := counts[value]; !exists {
			order = append(order, value)
		}
		counts[value]++
	}
	newCsv := make(SimpleCsv, 0, len(order)+1)
	newCsv = append(newCsv, []string{"value", "count"})
	for _, value := range order {
		newCsv = append(newCsv, []string{value, strconv.FormatInt(int64(counts[value]), 10)})
	}
	return newCsv, true
}
