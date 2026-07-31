package simplecsv

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"path/filepath"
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
//
// The write is atomic: the csv is first written to a temporary file in the
// same directory as filename and then renamed over it, so a failed or
// interrupted write cannot truncate or corrupt the destination. The temporary
// file (and therefore the destination after the rename) is created with mode
// 0600 (owner-readable only), so written files are not world-readable by
// default; callers that need different permissions can os.Chmod the result.
// Because the destination is replaced with os.Rename rather than opened, a
// symlink planted at filename is replaced instead of followed: the write does
// not follow a symlink at the destination.
func (s SimpleCsv) WriteCsvFileComma(filename string, comma rune) error {
	dir := filepath.Dir(filename)
	tmp, err := os.CreateTemp(dir, ".simplecsv-*")
	if err != nil {
		return fmt.Errorf("simplecsv: cannot create temp file for %q: %w", filename, err)
	}
	tmpName := tmp.Name()
	// os.CreateTemp opens with 0600 on Unix; chmod explicitly so the final
	// file is owner-readable only by default regardless of CreateTemp's mode.
	defer os.Remove(tmpName) // no-op once the temp has been renamed
	if cerr := os.Chmod(tmpName, 0600); cerr != nil {
		tmp.Close()
		return fmt.Errorf("simplecsv: cannot set permissions on temp file for %q: %w", filename, cerr)
	}
	werr := s.WriteTo(tmp, comma)
	cerr := tmp.Close()
	if werr != nil {
		return fmt.Errorf("simplecsv: cannot write %q: %w", filename, werr)
	}
	if cerr != nil {
		return fmt.Errorf("simplecsv: cannot close temp file for %q: %w", filename, cerr)
	}
	if rerr := os.Rename(tmpName, filename); rerr != nil {
		return fmt.Errorf("simplecsv: cannot rename temp file to %q: %w", filename, rerr)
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
