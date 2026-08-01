package simplecsv

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// AggOp describes the operation an aggregation applies to the Field column
// of the source csv.
type AggOp int

const (
	// AggCount counts the data rows of the group. Field is ignored and may
	// be empty.
	AggCount AggOp = iota
	// AggSum adds the Field cells parsed with strconv.ParseFloat; cells
	// that don't parse as numbers count as 0.
	AggSum
	// AggMin is the smallest finite numeric Field cell of the group; a
	// group without finite numeric cells produces an empty cell.
	AggMin
	// AggMax is the largest finite numeric Field cell of the group; a
	// group without finite numeric cells produces an empty cell.
	AggMax
	// AggFirst is the Field value of the first data row of the group.
	AggFirst
	// AggLast is the Field value of the last data row of the group.
	AggLast
	// AggJoin joins the non-empty Field values of the group with ",".
	AggJoin
)

// Agg describes one aggregation: it produces one output column for every
// group, aggregated from the Field column of the source csv with the
// operation Op. As is the output header: it must be non-empty and unique
// among the key field names and the other As names.
type Agg struct {
	Field string // source column; ignored for AggCount
	Op    AggOp
	As    string // output header; required; must be unique among keys+As
}

// GroupBy collapses the data rows of s into one output row per group,
// where a group is all the data rows whose key fields have the same
// values. The output header row is the key field names followed by the
// aggregation As names, and each output data row is the key values
// followed by one cell per aggregation, in the order of aggs. Groups
// appear in order of first occurrence (the csv order of their first row)
// and aggregations process the rows of a group in csv order.
//
// AggCount counts the data rows of the group. AggSum adds the Field cells
// parsed with strconv.ParseFloat: cells that don't parse as numbers count
// as 0. AggMin and AggMax use only finite numeric cells (NaN and infinities
// are skipped); a group without any finite numeric cell produces an empty
// cell. AggFirst and AggLast take the Field value of the first and last
// data row of the group. AggJoin joins the non-empty Field values with
// ",". Numeric results are formatted with strconv.FormatFloat(f, 'f', -1,
// 64), so integers have no decimal noise.
//
// The original csv is not modified and the result shares no data with it.
// ok is false if the csv is empty, no keys or no aggregations are given, a
// key or aggregation field does not exist, an As name is empty or
// duplicates another key or As name, or an aggregation operation is not
// one of the AggOp constants. On failure a copy of the csv is returned.
func (s SimpleCsv) GroupBy(keys []string, aggs []Agg) (SimpleCsv, bool) {
	result, err := s.GroupByE(keys, aggs)
	return result, err == nil
}

// GroupByE is like GroupBy, but it returns an error describing the reason of
// the failure instead of false. On failure it returns an independent copy of
// s.
func (s SimpleCsv) GroupByE(keys []string, aggs []Agg) (SimpleCsv, error) {
	if len(s) == 0 {
		return s.failE(errors.New("simplecsv: cannot group: csv is empty"))
	}
	if len(keys) == 0 {
		return s.failE(errors.New("simplecsv: cannot group: at least one key field is required"))
	}
	if len(aggs) == 0 {
		return s.failE(errors.New("simplecsv: cannot group: at least one aggregation is required"))
	}
	keyPositions := make([]int, 0, len(keys))
	headers := make([]string, 0, len(keys)+len(aggs))
	seen := make(map[string]struct{}, len(keys)+len(aggs))
	for _, key := range keys {
		if _, exists := seen[key]; exists {
			return s.failE(fmt.Errorf("simplecsv: cannot group: key field %q appears more than once", key))
		}
		seen[key] = struct{}{}
		headers = append(headers, key)
		position := s.GetHeaderPosition(key)
		if position == -1 {
			return s.failE(fmt.Errorf("simplecsv: cannot group: key field %q not found in the csv", key))
		}
		keyPositions = append(keyPositions, position)
	}
	type aggSpec struct {
		position int
		op       AggOp
	}
	specs := make([]aggSpec, len(aggs))
	for i, agg := range aggs {
		if agg.As == "" {
			return s.failE(fmt.Errorf("simplecsv: cannot group: aggregation %d has an empty As name", i))
		}
		if agg.Op < AggCount || agg.Op > AggJoin {
			return s.failE(fmt.Errorf("simplecsv: cannot group: aggregation %d has an invalid operation", i))
		}
		if _, exists := seen[agg.As]; exists {
			return s.failE(fmt.Errorf("simplecsv: cannot group: aggregation %d As name %q duplicates another key or aggregation", i, agg.As))
		}
		seen[agg.As] = struct{}{}
		headers = append(headers, agg.As)
		spec := aggSpec{position: -1, op: agg.Op}
		if agg.Op != AggCount {
			spec.position = s.GetHeaderPosition(agg.Field)
			if spec.position == -1 {
				return s.failE(fmt.Errorf("simplecsv: cannot group: aggregation %d field %q not found in the csv", i, agg.Field))
			}
		}
		specs[i] = spec
	}
	newCsv := SimpleCsv{copyRow(headers)}
	groupOrder := []string{}
	groupParts := make(map[string][]string)
	groupAccums := make(map[string][]aggAccum)
	for i := 1; i < len(s); i++ {
		keyParts := make([]string, len(keys))
		for j, position := range keyPositions {
			keyParts[j] = s[i][position]
		}
		key := encodeKey(keyParts...)
		accums, exists := groupAccums[key]
		if !exists {
			accums = make([]aggAccum, len(aggs))
			groupAccums[key] = accums
			groupParts[key] = keyParts
			groupOrder = append(groupOrder, key)
		}
		for j, spec := range specs {
			if spec.op == AggCount {
				accums[j].count++
				continue
			}
			accums[j].add(s[i][spec.position], spec.op)
		}
	}
	for _, key := range groupOrder {
		accums := groupAccums[key]
		row := make([]string, 0, len(keys)+len(aggs))
		row = append(row, groupParts[key]...)
		for j, spec := range specs {
			row = append(row, accums[j].result(spec.op))
		}
		newCsv = append(newCsv, row)
	}
	return newCsv, nil
}

// aggAccum accumulates the cells of one aggregation over the rows of one
// group.
type aggAccum struct {
	count    int
	sum      float64
	min      float64
	max      float64
	hasMin   bool
	hasMax   bool
	first    string
	firstSet bool
	last     string
	join     []string
}

// add folds one cell of the group into the accumulator for op.
func (a *aggAccum) add(cell string, op AggOp) {
	switch op {
	case AggSum:
		if f, err := strconv.ParseFloat(cell, 64); err == nil {
			a.sum += f
		}
	case AggMin:
		if f, ok := finiteFloat(cell); ok {
			if !a.hasMin || f < a.min {
				a.min = f
			}
			a.hasMin = true
		}
	case AggMax:
		if f, ok := finiteFloat(cell); ok {
			if !a.hasMax || f > a.max {
				a.max = f
			}
			a.hasMax = true
		}
	case AggFirst:
		if !a.firstSet {
			a.first = cell
			a.firstSet = true
		}
	case AggLast:
		a.last = cell
	case AggJoin:
		if cell != "" {
			a.join = append(a.join, cell)
		}
	}
}

// result formats the accumulated group as the output cell for op.
func (a aggAccum) result(op AggOp) string {
	switch op {
	case AggCount:
		return strconv.FormatInt(int64(a.count), 10)
	case AggSum:
		return strconv.FormatFloat(a.sum, 'f', -1, 64)
	case AggMin:
		if a.hasMin {
			return strconv.FormatFloat(a.min, 'f', -1, 64)
		}
	case AggMax:
		if a.hasMax {
			return strconv.FormatFloat(a.max, 'f', -1, 64)
		}
	case AggFirst:
		return a.first
	case AggLast:
		return a.last
	case AggJoin:
		return strings.Join(a.join, ",")
	}
	return ""
}

// finiteFloat parses cell as a finite number: NaN and infinities are
// rejected.
func finiteFloat(cell string) (float64, bool) {
	f, err := strconv.ParseFloat(cell, 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, false
	}
	return f, true
}
