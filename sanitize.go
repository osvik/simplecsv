package simplecsv

// SanitizeFormulas returns a copy of the csv where every cell whose first byte
// is one of the formula-injection trigger characters =, +, -, @, tab or
// carriage return is prefixed with a single quote ' (the Excel and
// LibreOffice Calc convention), so that spreadsheet applications treat the
// value as text instead of interpreting it as a formula.
//
// This mitigates CSV / formula injection: a cell whose value is, for example,
// "=cmd|'/c calc'!A1" triggers command execution when the file is opened in a
// spreadsheet, because encoding/csv does not neutralize such values on write
// (it only quotes fields that contain the delimiter, the quote character or a
// newline). Sanitizing is recommended whenever the file may contain
// attacker-controlled data (exported logs, form input, scraped content, etc.)
// and may later be opened in a spreadsheet.
//
// Escaping changes data: "=cmd|'/c calc'!A1" becomes "'=cmd|'/c calc'!A1" and
// a negative number like "-5" becomes "'-5" (the leading ' is hidden by the
// spreadsheet, which displays -5 as text). It is therefore opt-in: callers
// that do not want their bytes changed should not call it, and the unsanitized
// WriteTo / WriteCsvFile* functions write values verbatim by design. The
// written bytes are only changed when SanitizeFormulas is applied first, for
// example:
//
//	err = s.SanitizeFormulas().WriteCsvFileE("export.csv")
//	err = s.SanitizeFormulas().WriteTo(os.Stdout, ',')
//
// SanitizeFormulas returns an independent copy: the original csv is not
// modified and shares no data with the returned csv, like the other methods
// that return a SimpleCsv.
func (s SimpleCsv) SanitizeFormulas() SimpleCsv {
	out := make(SimpleCsv, len(s))
	for i, row := range s {
		newRow := make([]string, len(row))
		for j, cell := range row {
			newRow[j] = sanitizeCellFormulas(cell)
		}
		out[i] = newRow
	}
	return out
}

// sanitizeCellFormulas prefixes cell with a single quote ' when its first byte
// is a formula-injection trigger. Empty cells are returned unchanged. For
// multibyte UTF-8 runes the first byte is never one of the ASCII trigger
// characters, so non-ASCII content is left untouched.
func sanitizeCellFormulas(cell string) string {
	if cell == "" {
		return cell
	}
	switch cell[0] {
	case '=', '+', '-', '@', '\t', '\r':
		return "'" + cell
	}
	return cell
}
