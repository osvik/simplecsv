package simplecsv

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
)

// SimpleCsv is the type for simple csv
type SimpleCsv [][]string

// CreateEmptyCsv creates an empty CSV with the headers passed as a slice
// The headers are copied, changes to the original slice don't affect the csv
func CreateEmptyCsv(columnNames []string) SimpleCsv {
	a := make([][]string, 1)
	a[0] = copyRow(columnNames)
	return a
}

// CreateEmpyCsv creates an empty CSV with the headers passed as a slice
//
// Deprecated: use CreateEmptyCsv, this function was kept for compatibility
// with the misspelled name
func CreateEmpyCsv(columnNames []string) SimpleCsv {
	return CreateEmptyCsv(columnNames)
}

// ReadCsvFile reads a file and returns a SimpleCsv.
// The second value is false if there's an error reading the file or parsing the CSV.
func ReadCsvFile(filename string) (SimpleCsv, bool) {
	s, err := ReadCsvFileE(filename)
	return s, err == nil
}

// ReadCsvFileE reads a file and returns a SimpleCsv or an error.
func ReadCsvFileE(filename string) (SimpleCsv, error) {
	return ReadCsvFileComma(filename, ',')
}

// ReadCsvFileComma reads a delimited file (for example a semicolon or tab
// separated file) and returns a SimpleCsv or an error.
func ReadCsvFileComma(filename string, comma rune) (SimpleCsv, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("simplecsv: cannot open %q: %w", filename, err)
	}
	defer file.Close()
	return ReadCsv(file, comma)
}

// ReadCsv reads all the records from r using comma as the field separator
// and returns a SimpleCsv or an error.
func ReadCsv(r io.Reader, comma rune) (SimpleCsv, error) {
	reader := csv.NewReader(r)
	reader.Comma = comma
	allRecords, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("simplecsv: cannot parse csv: %w", err)
	}
	return allRecords, nil
}

// WriteCsvFile writes the SimpleCsv to a file.
// Returns false if there's an error creating or writing the file.
func (s SimpleCsv) WriteCsvFile(filename string) bool {
	return s.WriteCsvFileE(filename) == nil
}

// WriteCsvFileE writes the SimpleCsv to a file and returns an error on failure.
func (s SimpleCsv) WriteCsvFileE(filename string) error {
	return s.WriteCsvFileComma(filename, ',')
}

// WriteCsvFileComma writes the SimpleCsv to a file using comma as the field
// separator and returns an error on failure.
func (s SimpleCsv) WriteCsvFileComma(filename string, comma rune) error {
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("simplecsv: cannot create %q: %w", filename, err)
	}
	werr := s.WriteTo(file, comma)
	cerr := file.Close()
	if werr != nil {
		return werr
	}
	if cerr != nil {
		return fmt.Errorf("simplecsv: cannot close %q: %w", filename, cerr)
	}
	return nil
}

// WriteTo writes the SimpleCsv to w using comma as the field separator
// and returns an error on failure.
func (s SimpleCsv) WriteTo(w io.Writer, comma rune) error {
	cw := csv.NewWriter(w)
	cw.Comma = comma
	cw.WriteAll(s)
	if err := cw.Error(); err != nil {
		return fmt.Errorf("simplecsv: cannot write csv: %w", err)
	}
	return nil
}
