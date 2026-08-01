package simplecsv

import (
	"reflect"
	"testing"
)

func TestSimpleCsv_DiffByKey(t *testing.T) {
	tests := []struct {
		name        string
		s           SimpleCsv
		other       SimpleCsv
		key         string
		wantAdded   SimpleCsv
		wantRemoved SimpleCsv
		wantChanged SimpleCsv
		wantOk      bool
	}{
		{
			name: "DiffByKeyMixed",
			s: SimpleCsv{
				{"id", "val"},
				{"1", "a"},
				{"2", "b"},
				{"3", "c"},
			},
			other: SimpleCsv{
				{"id", "val"},
				{"2", "b"},
				{"3", "x"},
				{"4", "d"},
			},
			key: "id",
			wantAdded: SimpleCsv{
				{"id", "val"},
				{"4", "d"},
			},
			wantRemoved: SimpleCsv{
				{"id", "val"},
				{"1", "a"},
			},
			wantChanged: SimpleCsv{
				{"id", "val"},
				{"3", "c"},
			},
			wantOk: true,
		},
		{
			name: "DiffByKeyAllAdded",
			s: SimpleCsv{
				{"id", "val"},
			},
			other: SimpleCsv{
				{"id", "val"},
				{"1", "a"},
				{"2", "b"},
			},
			key: "id",
			wantAdded: SimpleCsv{
				{"id", "val"},
				{"1", "a"},
				{"2", "b"},
			},
			wantRemoved: SimpleCsv{
				{"id", "val"},
			},
			wantChanged: SimpleCsv{
				{"id", "val"},
			},
			wantOk: true,
		},
		{
			name: "DiffByKeyAllRemoved",
			s: SimpleCsv{
				{"id", "val"},
				{"1", "a"},
				{"2", "b"},
			},
			other: SimpleCsv{
				{"id", "val"},
			},
			key: "id",
			wantAdded: SimpleCsv{
				{"id", "val"},
			},
			wantRemoved: SimpleCsv{
				{"id", "val"},
				{"1", "a"},
				{"2", "b"},
			},
			wantChanged: SimpleCsv{
				{"id", "val"},
			},
			wantOk: true,
		},
		{
			name: "DiffByKeyUnchanged",
			s: SimpleCsv{
				{"id", "val"},
				{"1", "a"},
				{"2", "b"},
			},
			other: SimpleCsv{
				{"id", "val"},
				{"1", "a"},
				{"2", "b"},
			},
			key: "id",
			wantAdded: SimpleCsv{
				{"id", "val"},
			},
			wantRemoved: SimpleCsv{
				{"id", "val"},
			},
			wantChanged: SimpleCsv{
				{"id", "val"},
			},
			wantOk: true,
		},
		{
			name: "DiffByKeyChangedKeepsLeftValues",
			s: SimpleCsv{
				{"id", "name"},
				{"1", "ana"},
				{"2", "ben"},
			},
			other: SimpleCsv{
				{"id", "name"},
				{"1", "ana2"},
				{"2", "ben"},
			},
			key: "id",
			wantAdded: SimpleCsv{
				{"id", "name"},
			},
			wantRemoved: SimpleCsv{
				{"id", "name"},
			},
			wantChanged: SimpleCsv{
				{"id", "name"},
				{"1", "ana"},
			},
			wantOk: true,
		},
		{
			name: "DiffByKeyDifferentSchemas",
			s: SimpleCsv{
				{"id", "name"},
				{"1", "ana"},
			},
			other: SimpleCsv{
				{"id", "name", "age"},
				{"1", "ana", "30"},
				{"2", "ben", "25"},
			},
			key: "id",
			wantAdded: SimpleCsv{
				{"id", "name", "age"},
				{"2", "ben", "25"},
			},
			wantRemoved: SimpleCsv{
				{"id", "name"},
			},
			wantChanged: SimpleCsv{
				{"id", "name"},
				{"1", "ana"},
			},
			wantOk: true,
		},
		{
			name:   "DiffByKeyEmptyCsvLeft",
			s:      SimpleCsv{},
			other:  SimpleCsv{{"id", "val"}, {"1", "a"}},
			key:    "id",
			wantOk: false,
		},
		{
			name:   "DiffByKeyEmptyCsvRight",
			s:      SimpleCsv{{"id", "val"}, {"1", "a"}},
			other:  SimpleCsv{},
			key:    "id",
			wantOk: false,
		},
		{
			name:   "DiffByKeyMissingKeyLeft",
			s:      SimpleCsv{{"id", "val"}, {"1", "a"}},
			other:  SimpleCsv{{"id", "val"}, {"1", "a"}},
			key:    "no",
			wantOk: false,
		},
		{
			name: "DiffByKeyMissingKeyRight",
			s:    SimpleCsv{{"id", "val"}, {"1", "a"}},
			other: SimpleCsv{
				{"other", "val"},
				{"1", "a"},
			},
			key:    "id",
			wantOk: false,
		},
		{
			name: "DiffByKeyDuplicateKeyLeft",
			s: SimpleCsv{
				{"id", "val"},
				{"1", "a"},
				{"1", "b"},
			},
			other: SimpleCsv{
				{"id", "val"},
				{"1", "a"},
			},
			key:    "id",
			wantOk: false,
		},
		{
			name: "DiffByKeyDuplicateKeyRight",
			s: SimpleCsv{
				{"id", "val"},
				{"1", "a"},
			},
			other: SimpleCsv{
				{"id", "val"},
				{"1", "a"},
				{"1", "b"},
			},
			key:    "id",
			wantOk: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotAdded, gotRemoved, gotChanged, gotOk := tt.s.DiffByKey(tt.other, tt.key)
			if !reflect.DeepEqual(gotAdded, tt.wantAdded) {
				t.Errorf("SimpleCsv.DiffByKey() added = %v, want %v", gotAdded, tt.wantAdded)
			}
			if !reflect.DeepEqual(gotRemoved, tt.wantRemoved) {
				t.Errorf("SimpleCsv.DiffByKey() removed = %v, want %v", gotRemoved, tt.wantRemoved)
			}
			if !reflect.DeepEqual(gotChanged, tt.wantChanged) {
				t.Errorf("SimpleCsv.DiffByKey() changed = %v, want %v", gotChanged, tt.wantChanged)
			}
			if gotOk != tt.wantOk {
				t.Errorf("SimpleCsv.DiffByKey() ok = %v, want %v", gotOk, tt.wantOk)
			}
		})
	}
}

// The original csvs are not modified and the results share no data with them.

func TestDiffByKeyResultsAreIndependent(t *testing.T) {
	wantS := SimpleCsv{
		{"id", "name"},
		{"1", "ana"},
		{"2", "ben"},
	}
	wantOther := SimpleCsv{
		{"id", "name", "age"},
		{"1", "ana", "30"},
		{"3", "carl", "40"},
	}
	s := SimpleCsv{
		{"id", "name"},
		{"1", "ana"},
		{"2", "ben"},
	}
	other := SimpleCsv{
		{"id", "name", "age"},
		{"1", "ana", "30"},
		{"3", "carl", "40"},
	}

	added, removed, changed, ok := s.DiffByKey(other, "id")
	if !ok {
		t.Fatalf("DiffByKey() ok = false, want true")
	}
	added[1][0] = "CHANGED"
	removed[1][0] = "CHANGED"
	changed[1][0] = "CHANGED"
	if !reflect.DeepEqual(s, wantS) {
		t.Errorf("mutating DiffByKey results changed s: %v", s)
	}
	if !reflect.DeepEqual(other, wantOther) {
		t.Errorf("mutating DiffByKey results changed other: %v", other)
	}

	added, removed, changed, ok = s.DiffByKey(other, "no")
	if ok {
		t.Fatalf("DiffByKey() ok = true, want false")
	}
	if added != nil || removed != nil || changed != nil {
		t.Errorf("DiffByKey() failure = %v, %v, %v, want nil, nil, nil", added, removed, changed)
	}
	if !reflect.DeepEqual(s, wantS) {
		t.Errorf("DiffByKey() failure changed s: %v", s)
	}
	if !reflect.DeepEqual(other, wantOther) {
		t.Errorf("DiffByKey() failure changed other: %v", other)
	}
}
