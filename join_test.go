package simplecsv

import (
	"reflect"
	"testing"
)

func TestJoinByField(t *testing.T) {
	people := SimpleCsv{
		{"ID", "Name"},
		{"1", "Ana"},
		{"2", "Bob"},
		{"3", "Cid"},
	}
	ages := SimpleCsv{
		{"Age", "ID"},
		{"30", "1"},
		{"7", "2"},
	}

	joined, ok := people.JoinByField(ages, "ID")
	if !ok {
		t.Fatalf("JoinByField() ok = false, want true")
	}
	want := SimpleCsv{
		{"ID", "Name", "Age"},
		{"1", "Ana", "30"},
		{"2", "Bob", "7"},
	}
	if !reflect.DeepEqual(joined, want) {
		t.Errorf("JoinByField() = %v, want %v", joined, want)
	}
}

func TestLeftJoinByField(t *testing.T) {
	people := SimpleCsv{
		{"ID", "Name"},
		{"1", "Ana"},
		{"2", "Bob"},
		{"3", "Cid"},
	}
	ages := SimpleCsv{
		{"ID", "Age"},
		{"1", "30"},
	}

	joined, ok := people.LeftJoinByField(ages, "ID")
	if !ok {
		t.Fatalf("LeftJoinByField() ok = false, want true")
	}
	want := SimpleCsv{
		{"ID", "Name", "Age"},
		{"1", "Ana", "30"},
		{"2", "Bob", ""},
		{"3", "Cid", ""},
	}
	if !reflect.DeepEqual(joined, want) {
		t.Errorf("LeftJoinByField() = %v, want %v", joined, want)
	}

	// left join against a csv with only headers keeps all the rows of s
	empty := SimpleCsv{{"ID", "Age"}}
	joined, ok = people.LeftJoinByField(empty, "ID")
	if !ok {
		t.Fatalf("LeftJoinByField() ok = false, want true")
	}
	wantAll := SimpleCsv{
		{"ID", "Name", "Age"},
		{"1", "Ana", ""},
		{"2", "Bob", ""},
		{"3", "Cid", ""},
	}
	if !reflect.DeepEqual(joined, wantAll) {
		t.Errorf("LeftJoinByField() = %v, want %v", joined, wantAll)
	}
}

func TestJoinByFieldDuplicateValues(t *testing.T) {
	s := SimpleCsv{
		{"ID", "Name"},
		{"1", "Ana"},
		{"1", "Ann"},
	}
	other := SimpleCsv{
		{"ID", "City"},
		{"1", "Lisbon"},
		{"1", "Madrid"},
	}

	joined, ok := s.JoinByField(other, "ID")
	if !ok {
		t.Fatalf("JoinByField() ok = false, want true")
	}
	want := SimpleCsv{
		{"ID", "Name", "City"},
		{"1", "Ana", "Lisbon"},
		{"1", "Ana", "Madrid"},
		{"1", "Ann", "Lisbon"},
		{"1", "Ann", "Madrid"},
	}
	if !reflect.DeepEqual(joined, want) {
		t.Errorf("JoinByField() = %v, want %v", joined, want)
	}
}

func TestJoinByFieldMissingField(t *testing.T) {
	s := SimpleCsv{{"ID", "Name"}, {"1", "Ana"}}
	other := SimpleCsv{{"ID", "Age"}, {"1", "30"}}

	got, ok := s.JoinByField(other, "NoField")
	if ok {
		t.Errorf("JoinByField() ok = true, want false for a field missing in both csvs")
	}
	if !reflect.DeepEqual(got, s) {
		t.Errorf("JoinByField() = %v, want the unchanged csv %v", got, s)
	}

	got, ok = s.JoinByField(other, "Name")
	if ok {
		t.Errorf("JoinByField() ok = true, want false for a field missing in other")
	}
	if !reflect.DeepEqual(got, s) {
		t.Errorf("JoinByField() = %v, want the unchanged csv %v", got, s)
	}

	got, ok = s.LeftJoinByField(other, "Age")
	if ok {
		t.Errorf("LeftJoinByField() ok = true, want false for a field missing in s")
	}
	if !reflect.DeepEqual(got, s) {
		t.Errorf("LeftJoinByField() = %v, want the unchanged csv %v", got, s)
	}
}

func TestJoinByFieldRaggedRows(t *testing.T) {
	s := SimpleCsv{
		{"ID", "Name"},
		{},                    // join value treated as ""
		{"1"},                 // Name missing
		{"2", "Bob", "extra"}, // cell beyond the header width
	}
	other := SimpleCsv{
		{"ID", "Age"},
		{"", "99"}, // matches the empty join value
		{"1"},      // Age missing
		{"2", "7"},
	}

	joined, ok := s.JoinByField(other, "ID")
	if !ok {
		t.Fatalf("JoinByField() ok = false, want true")
	}
	want := SimpleCsv{
		{"ID", "Name", "Age"},
		{"", "", "99"},
		{"1", "", ""},
		{"2", "Bob", "7"},
	}
	if !reflect.DeepEqual(joined, want) {
		t.Errorf("JoinByField() = %v, want %v", joined, want)
	}
}

func TestJoinByFieldCaseMatters(t *testing.T) {
	s := SimpleCsv{{"ID", "Name"}, {"ana", "Ana"}}
	other := SimpleCsv{{"ID", "Age"}, {"ANA", "30"}}

	joined, ok := s.JoinByField(other, "ID")
	if !ok {
		t.Fatalf("JoinByField() ok = false, want true")
	}
	want := SimpleCsv{{"ID", "Name", "Age"}}
	if !reflect.DeepEqual(joined, want) {
		t.Errorf("JoinByField() = %v, want only the headers %v", joined, want)
	}
}

func TestJoinByFieldHeaderCollision(t *testing.T) {
	s := SimpleCsv{{"ID", "Name"}, {"1", "Ana"}}
	other := SimpleCsv{{"ID", "Name"}, {"1", "Ana Again"}}
	want := SimpleCsv{{"ID", "Name"}, {"1", "Ana"}}

	joined, ok := s.JoinByField(other, "ID")
	if ok {
		t.Fatalf("JoinByField() ok = true, want false for colliding non-join headers")
	}
	if !reflect.DeepEqual(joined, want) {
		t.Errorf("JoinByField() = %v, want unchanged %v", joined, want)
	}
	joined[0][0] = "CHANGED"
	if s[0][0] != "ID" {
		t.Errorf("mutating failed join result changed source: %v", s)
	}

	_, ok = s.LeftJoinByField(other, "ID")
	if ok {
		t.Fatalf("LeftJoinByField() ok = true, want false for colliding non-join headers")
	}
}

func TestJoinByFieldSourcesUnchanged(t *testing.T) {
	s := SimpleCsv{{"ID", "Name"}, {"1", "Ana"}}
	other := SimpleCsv{{"ID", "Age"}, {"1", "30"}}
	sCopy := SimpleCsv{{"ID", "Name"}, {"1", "Ana"}}
	otherCopy := SimpleCsv{{"ID", "Age"}, {"1", "30"}}

	joined, ok := s.JoinByField(other, "ID")
	if !ok {
		t.Fatalf("JoinByField() ok = false, want true")
	}
	if !reflect.DeepEqual(s, sCopy) {
		t.Errorf("JoinByField() modified the source csv: %v", s)
	}
	if !reflect.DeepEqual(other, otherCopy) {
		t.Errorf("JoinByField() modified the other csv: %v", other)
	}

	// mutating the result must not change the sources
	joined[0][0] = "CHANGED"
	joined[1][0] = "CHANGED"
	joined[1][2] = "CHANGED"
	if !reflect.DeepEqual(s, sCopy) {
		t.Errorf("mutating the join result changed the source csv: %v", s)
	}
	if !reflect.DeepEqual(other, otherCopy) {
		t.Errorf("mutating the join result changed the other csv: %v", other)
	}
}
