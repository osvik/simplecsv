package simplecsv

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
)

// SimpleCsv is the type for simple csv
type SimpleCsv [][]string

// CreateEmptyCsv creates an empty CSV with the headers passed as a slice.
// The headers are copied, changes to the original slice don't affect the csv.
// Header names must be unique, like database columns: if columnNames contains
// duplicates the returned error is non-nil and the returned csv is nil.
func CreateEmptyCsv(columnNames []string) (SimpleCsv, error) {
	if hasDuplicateHeaders(columnNames) {
		return nil, fmt.Errorf("simplecsv: duplicate header names are not allowed: %v", columnNames)
	}
	a := make([][]string, 1)
	a[0] = copyRow(columnNames)
	return a, nil
}

// CreateEmpyCsv creates an empty CSV with the headers passed as a slice
//
// Deprecated: use CreateEmptyCsv, this function was kept for compatibility
// with the misspelled name
func CreateEmpyCsv(columnNames []string) (SimpleCsv, error) {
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
//
// The first record is treated as the header row. Header names must be unique,
// like database columns: a file with duplicate headers in the first row is
// rejected with an error. All rows must have the same number of fields as the
// header row: a ragged file is rejected with an error. This makes uniform row
// width an invariant of a SimpleCsv, alongside the unique-headers invariant.
func ReadCsv(r io.Reader, comma rune) (SimpleCsv, error) {
	reader := csv.NewReader(r)
	reader.Comma = comma
	// FieldsPerRecord 0 (the encoding/csv default) records the field count of
	// the first record and rejects any subsequent record with a different field
	// count. Set it explicitly: ragged files are rejected, never accepted.
	reader.FieldsPerRecord = 0
	allRecords, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("simplecsv: cannot parse csv: %w", err)
	}
	if len(allRecords) == 0 {
		return allRecords, nil
	}
	if hasDuplicateHeaders(allRecords[0]) {
		return nil, fmt.Errorf("simplecsv: duplicate header names are not allowed: %v", allRecords[0])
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
