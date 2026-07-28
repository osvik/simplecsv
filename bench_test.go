package simplecsv

import (
	"fmt"
	"testing"
)

// benchCsv returns a csv with cols columns and rows data rows
func benchCsv(cols, rows int) SimpleCsv {
	header := make([]string, cols)
	for c := range header {
		header[c] = fmt.Sprintf("col%d", c)
	}
	s := SimpleCsv{header}
	for r := 0; r < rows; r++ {
		row := make([]string, cols)
		for c := range row {
			row[c] = fmt.Sprintf("v%d-%d", r, c)
		}
		s = append(s, row)
	}
	return s
}

func BenchmarkUpdateRowCellsFromMap(b *testing.B) {
	s := benchCsv(50, 1000)
	update := map[string]string{"col0": "x", "col25": "y", "col49": "z"}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.UpdateRowCellsFromMap(500, update)
	}
}

func BenchmarkOnlyThisFields(b *testing.B) {
	s := benchCsv(50, 1000)
	fields := make([]string, 10)
	for i := range fields {
		fields[i] = fmt.Sprintf("col%d", i*5)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.OnlyThisFields(fields)
	}
}
