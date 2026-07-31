package simplecsv

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
)

// SanitizeFormulas prefixes the formula-injection trigger characters
// (=, +, -, @, tab, carriage return) with a single quote and leaves every
// other cell unchanged.

func TestSanitizeFormulas(t *testing.T) {
	s := SimpleCsv{
		{"Name", "Formula", "Number", "Link", "Note"},
		{"Ana", "=cmd|'/c calc'!A1", "1", "\there", "plain"},
		{"Bob", "+SUM(A1:A2)", "-5", "tab:\tmid", ""},
		{"Cid", "@echo off", "-3.14", "", "hibou"},
	}
	got := s.SanitizeFormulas()
	want := SimpleCsv{
		{"Name", "Formula", "Number", "Link", "Note"},
		{"Ana", "'=cmd|'/c calc'!A1", "1", "'\there", "plain"},
		{"Bob", "'+SUM(A1:A2)", "'-5", "tab:\tmid", ""},
		{"Cid", "'@echo off", "'-3.14", "", "hibou"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("SanitizeFormulas() = %v, want %v", got, want)
	}
	// The original csv is not modified and shares no data with the result.
	if s[1][1] != "=cmd|'/c calc'!A1" {
		t.Errorf("SanitizeFormulas() modified the original csv: %v", s[1][1])
	}
}

func TestSanitizeFormulasCarriageReturn(t *testing.T) {
	s := SimpleCsv{{"X"}, {"\rinject"}}
	got := s.SanitizeFormulas()
	if got[0][0] != "X" || got[1][0] != "'\rinject" {
		t.Errorf("SanitizeFormulas() = %v, want header X and CR cell quoted", got)
	}
}

func TestSanitizeFormulasLineFeedAndFullWidth(t *testing.T) {
	s := SimpleCsv{
		{"A"},
		{"\n=1+1"},
		{"\uFF1D1+1"},
		{"\uFF0B1"},
		{"\uFF0D1"},
		{"\uFF20x"},
	}
	got := s.SanitizeFormulas()
	want := SimpleCsv{
		{"A"},
		{"'\n=1+1"},
		{"'\uFF1D1+1"},
		{"'\uFF0B1"},
		{"'\uFF0D1"},
		{"'\uFF20x"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("SanitizeFormulas() = %v, want %v", got, want)
	}
}

func TestSanitizeFormulasEmptyAndSafe(t *testing.T) {
	// Empty and safe cells are returned unchanged, including non-ASCII content
	// whose first byte is never one of the ASCII trigger characters.
	s := SimpleCsv{
		{"A", "B", "C", "D", "E"},
		{"", "safe", "1", "héé", "5m"},
	}
	got := s.SanitizeFormulas()
	want := SimpleCsv{
		{"A", "B", "C", "D", "E"},
		{"", "safe", "1", "héé", "5m"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("SanitizeFormulas() = %v, want %v", got, want)
	}
	if &got[1][1] == &s[1][1] {
		t.Errorf("SanitizeFormulas() shares data with the original csv")
	}
}

func TestSanitizeFormulasEmptyCsv(t *testing.T) {
	var s SimpleCsv
	got := s.SanitizeFormulas()
	if len(got) != 0 {
		t.Errorf("SanitizeFormulas() on empty csv = %v, want empty", got)
	}
}

func TestSanitizeFormulasNeutralizesOnWrite(t *testing.T) {
	s := SimpleCsv{
		{"x"},
		{"=cmd|'/c calc'!A1"},
		{"123"},
		{"hibou"},
	}

	// The sanitized write prefixes the formula cell with a single quote.
	var safe bytes.Buffer
	if err := s.SanitizeFormulas().WriteTo(&safe, ','); err != nil {
		t.Fatalf("WriteTo() unexpected error = %v", err)
	}
	safeOut := safe.String()
	if !strings.Contains(safeOut, "'=cmd|'/c calc'!A1") {
		t.Errorf("sanitized write = %q, want the leading quote to neutralize the formula", safeOut)
	}
	if !strings.Contains(safeOut, "123") || !strings.Contains(safeOut, "hibou") {
		t.Errorf("sanitized write = %q, safe cells should be unchanged", safeOut)
	}

	// The unsanitized write leaves the formula intact (the vulnerability).
	var raw bytes.Buffer
	if err := s.WriteTo(&raw, ','); err != nil {
		t.Fatalf("WriteTo() unexpected error = %v", err)
	}
	rawOut := raw.String()
	if !strings.Contains(rawOut, "=cmd|'/c calc'!A1") {
		t.Errorf("unsanitized write = %q, want the formula verbatim", rawOut)
	}
	if strings.Contains(rawOut, "'=cmd") {
		t.Errorf("unsanitized write = %q, should not prefix with a quote", rawOut)
	}
}
