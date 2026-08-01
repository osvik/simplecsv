package simplecsv

// Concat returns a new csv with the data rows of all the csvs stacked
// vertically: the result header row is the header row of the first
// non-empty csv, followed by copies of the data rows of every csv in
// argument order. Every csv with a header row must have exactly the same
// header names in the same order; empty csvs (without a header row) are
// skipped. The original csvs are not modified and the result shares no
// data with them. If there is no non-empty csv, or two csvs have different
// headers, it returns nil and false.
func Concat(csvs ...SimpleCsv) (SimpleCsv, bool) {
	var headers SimpleCsv
	first := -1
	for i, c := range csvs {
		if len(c) > 0 {
			first = i
			headers = c
			break
		}
	}
	if first == -1 {
		return nil, false
	}
	result := SimpleCsv{copyRow(headers[0])}
	for _, c := range csvs {
		if len(c) == 0 {
			continue
		}
		if !headers.sameHeaders(c) {
			return nil, false
		}
		for i := 1; i < len(c); i++ {
			result = append(result, copyRow(c[i]))
		}
	}
	return result, true
}
