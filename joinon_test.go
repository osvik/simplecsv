package simplecsv

import (
	"reflect"
	"testing"
)

func TestSimpleCsv_JoinOn(t *testing.T) {
	type args struct {
		other       SimpleCsv
		leftFields  []string
		rightFields []string
	}
	tests := []struct {
		name  string
		s     SimpleCsv
		args  args
		want  SimpleCsv
		want1 bool
	}{
		{
			name: "JoinOnTwoKeys",
			s: SimpleCsv{
				{"Country", "SKU", "Name"},
				{"PT", "A1", "Cork"},
				{"PT", "B2", "Wine"},
				{"ES", "C3", "Paella"},
			},
			args: args{
				other: SimpleCsv{
					{"Sku", "Country", "Price"},
					{"A1", "PT", "2.0"},
					{"B2", "PT", "7.5"},
					{"C3", "ES", "12.0"},
				},
				leftFields:  []string{"Country", "SKU"},
				rightFields: []string{"Country", "Sku"},
			},
			want: SimpleCsv{
				{"Country", "SKU", "Name", "Price"},
				{"PT", "A1", "Cork", "2.0"},
				{"PT", "B2", "Wine", "7.5"},
				{"ES", "C3", "Paella", "12.0"},
			},
			want1: true,
		},
		{
			name: "JoinOnAllRightKeyColumnsDropped",
			s: SimpleCsv{
				{"Country", "SKU", "Name"},
				{"PT", "A1", "Cork"},
			},
			args: args{
				other: SimpleCsv{
					{"Country", "Sku", "Price", "Currency"},
					{"PT", "A1", "2.0", "EUR"},
				},
				leftFields:  []string{"Country", "SKU"},
				rightFields: []string{"Country", "Sku"},
			},
			want: SimpleCsv{
				{"Country", "SKU", "Name", "Price", "Currency"},
				{"PT", "A1", "Cork", "2.0", "EUR"},
			},
			want1: true,
		},
		{
			name: "JoinOnPartialMatchDropsRow",
			s: SimpleCsv{
				{"Country", "SKU", "Name"},
				{"PT", "A1", "Cork"},
				{"PT", "X9", "Wrong Country Match"},
			},
			args: args{
				other: SimpleCsv{
					{"Country", "Sku", "Price"},
					{"ES", "X9", "5.0"},
					{"PT", "A1", "2.0"},
				},
				leftFields:  []string{"Country", "SKU"},
				rightFields: []string{"Country", "Sku"},
			},
			want: SimpleCsv{
				{"Country", "SKU", "Name", "Price"},
				{"PT", "A1", "Cork", "2.0"},
			},
			want1: true,
		},
		{
			name: "JoinOnDuplicateKeysCartesian",
			s: SimpleCsv{
				{"Country", "SKU", "Name"},
				{"PT", "A1", "Cork"},
				{"PT", "A1", "Cork Extra"},
			},
			args: args{
				other: SimpleCsv{
					{"Country", "Sku", "Price"},
					{"PT", "A1", "2.0"},
					{"PT", "A1", "2.5"},
				},
				leftFields:  []string{"Country", "SKU"},
				rightFields: []string{"Country", "Sku"},
			},
			want: SimpleCsv{
				{"Country", "SKU", "Name", "Price"},
				{"PT", "A1", "Cork", "2.0"},
				{"PT", "A1", "Cork", "2.5"},
				{"PT", "A1", "Cork Extra", "2.0"},
				{"PT", "A1", "Cork Extra", "2.5"},
			},
			want1: true,
		},
		{
			name: "JoinOnKeyValuesWithSeparatorsDoNotCollide",
			s: SimpleCsv{
				{"A", "B", "V"},
				{"x", "y|z", "left"},
			},
			args: args{
				other: SimpleCsv{
					{"A", "B", "W"},
					{"x|y", "z", "right"},
				},
				leftFields:  []string{"A", "B"},
				rightFields: []string{"A", "B"},
			},
			want: SimpleCsv{
				{"A", "B", "V", "W"},
			},
			want1: true,
		},
		{
			name: "JoinOnCaseMatters",
			s: SimpleCsv{
				{"Country", "SKU", "Name"},
				{"pt", "a1", "Cork"},
			},
			args: args{
				other: SimpleCsv{
					{"Country", "Sku", "Price"},
					{"PT", "A1", "2.0"},
				},
				leftFields:  []string{"Country", "SKU"},
				rightFields: []string{"Country", "Sku"},
			},
			want: SimpleCsv{
				{"Country", "SKU", "Name", "Price"},
			},
			want1: true,
		},
		{
			name: "JoinOnRaggedRows",
			s: SimpleCsv{
				{"Country", "SKU", "Name"},
				{},
				{"PT", "A1", "Cork"},
			},
			args: args{
				other: SimpleCsv{
					{"Country", "Sku", "Price"},
					{"", "", "99"},
					{"PT", "A1", "2.0"},
				},
				leftFields:  []string{"Country", "SKU"},
				rightFields: []string{"Country", "Sku"},
			},
			want: SimpleCsv{
				{"Country", "SKU", "Name", "Price"},
				{"", "", "", "99"},
				{"PT", "A1", "Cork", "2.0"},
			},
			want1: true,
		},
		{
			name: "JoinOnMissingLeftField",
			s: SimpleCsv{
				{"Country", "SKU", "Name"},
				{"PT", "A1", "Cork"},
			},
			args: args{
				other: SimpleCsv{
					{"Country", "Sku", "Price"},
					{"PT", "A1", "2.0"},
				},
				leftFields:  []string{"Country", "NoField"},
				rightFields: []string{"Country", "Sku"},
			},
			want: SimpleCsv{
				{"Country", "SKU", "Name"},
				{"PT", "A1", "Cork"},
			},
			want1: false,
		},
		{
			name: "JoinOnMissingRightField",
			s: SimpleCsv{
				{"Country", "SKU", "Name"},
				{"PT", "A1", "Cork"},
			},
			args: args{
				other: SimpleCsv{
					{"Country", "Sku", "Price"},
					{"PT", "A1", "2.0"},
				},
				leftFields:  []string{"Country", "SKU"},
				rightFields: []string{"Country", "NoField"},
			},
			want: SimpleCsv{
				{"Country", "SKU", "Name"},
				{"PT", "A1", "Cork"},
			},
			want1: false,
		},
		{
			name: "JoinOnLengthMismatch",
			s: SimpleCsv{
				{"Country", "SKU", "Name"},
				{"PT", "A1", "Cork"},
			},
			args: args{
				other: SimpleCsv{
					{"Country", "Sku", "Price"},
					{"PT", "A1", "2.0"},
				},
				leftFields:  []string{"Country"},
				rightFields: []string{"Country", "Sku"},
			},
			want: SimpleCsv{
				{"Country", "SKU", "Name"},
				{"PT", "A1", "Cork"},
			},
			want1: false,
		},
		{
			name: "JoinOnEmptyFields",
			s: SimpleCsv{
				{"Country", "SKU", "Name"},
				{"PT", "A1", "Cork"},
			},
			args: args{
				other: SimpleCsv{
					{"Country", "Sku", "Price"},
					{"PT", "A1", "2.0"},
				},
				leftFields:  []string{},
				rightFields: []string{},
			},
			want: SimpleCsv{
				{"Country", "SKU", "Name"},
				{"PT", "A1", "Cork"},
			},
			want1: false,
		},
		{
			name: "JoinOnHeaderCollision",
			s: SimpleCsv{
				{"Country", "SKU", "Name"},
				{"PT", "A1", "Cork"},
			},
			args: args{
				other: SimpleCsv{
					{"Country", "Sku", "Name"},
					{"PT", "A1", "Cork Again"},
				},
				leftFields:  []string{"Country", "SKU"},
				rightFields: []string{"Country", "Sku"},
			},
			want: SimpleCsv{
				{"Country", "SKU", "Name"},
				{"PT", "A1", "Cork"},
			},
			want1: false,
		},
		{
			name:  "JoinOnEmptyReceiver",
			s:     SimpleCsv{},
			args:  args{other: SimpleCsv{{"Country", "Sku"}, {"PT", "A1"}}, leftFields: []string{"Country"}, rightFields: []string{"Country"}},
			want:  SimpleCsv{},
			want1: false,
		},
		{
			name: "JoinOnEmptyOther",
			s: SimpleCsv{
				{"Country", "SKU"},
				{"PT", "A1"},
			},
			args: args{
				other:       SimpleCsv{},
				leftFields:  []string{"Country"},
				rightFields: []string{"Country"},
			},
			want: SimpleCsv{
				{"Country", "SKU"},
				{"PT", "A1"},
			},
			want1: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got1 := tt.s.JoinOn(tt.args.other, tt.args.leftFields, tt.args.rightFields)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SimpleCsv.JoinOn() got = %v, want %v", got, tt.want)
			}
			if got1 != tt.want1 {
				t.Errorf("SimpleCsv.JoinOn() got1 = %v, want %v", got1, tt.want1)
			}
		})
	}
}

func TestSimpleCsv_LeftJoinOn(t *testing.T) {
	type args struct {
		other       SimpleCsv
		leftFields  []string
		rightFields []string
	}
	tests := []struct {
		name  string
		s     SimpleCsv
		args  args
		want  SimpleCsv
		want1 bool
	}{
		{
			name: "LeftJoinOnKeepsUnmatchedLeftRows",
			s: SimpleCsv{
				{"Country", "SKU", "Name"},
				{"PT", "A1", "Cork"},
				{"PT", "B2", "Wine"},
				{"ES", "C3", "Paella"},
			},
			args: args{
				other: SimpleCsv{
					{"Country", "Sku", "Price"},
					{"PT", "A1", "2.0"},
				},
				leftFields:  []string{"Country", "SKU"},
				rightFields: []string{"Country", "Sku"},
			},
			want: SimpleCsv{
				{"Country", "SKU", "Name", "Price"},
				{"PT", "A1", "Cork", "2.0"},
				{"PT", "B2", "Wine", ""},
				{"ES", "C3", "Paella", ""},
			},
			want1: true,
		},
		{
			name: "LeftJoinOnHeaderOnlyOther",
			s: SimpleCsv{
				{"Country", "SKU", "Name"},
				{"PT", "A1", "Cork"},
			},
			args: args{
				other: SimpleCsv{
					{"Country", "Sku", "Price"},
				},
				leftFields:  []string{"Country", "SKU"},
				rightFields: []string{"Country", "Sku"},
			},
			want: SimpleCsv{
				{"Country", "SKU", "Name", "Price"},
				{"PT", "A1", "Cork", ""},
			},
			want1: true,
		},
		{
			name: "LeftJoinOnMissingRightField",
			s: SimpleCsv{
				{"Country", "SKU", "Name"},
				{"PT", "A1", "Cork"},
			},
			args: args{
				other: SimpleCsv{
					{"Country", "Sku", "Price"},
					{"PT", "A1", "2.0"},
				},
				leftFields:  []string{"Country", "SKU"},
				rightFields: []string{"Country", "NoField"},
			},
			want: SimpleCsv{
				{"Country", "SKU", "Name"},
				{"PT", "A1", "Cork"},
			},
			want1: false,
		},
		{
			name: "LeftJoinOnHeaderCollision",
			s: SimpleCsv{
				{"Country", "SKU", "Name"},
				{"PT", "A1", "Cork"},
			},
			args: args{
				other: SimpleCsv{
					{"Country", "Sku", "Name"},
					{"PT", "A1", "Cork Again"},
				},
				leftFields:  []string{"Country", "SKU"},
				rightFields: []string{"Country", "Sku"},
			},
			want: SimpleCsv{
				{"Country", "SKU", "Name"},
				{"PT", "A1", "Cork"},
			},
			want1: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got1 := tt.s.LeftJoinOn(tt.args.other, tt.args.leftFields, tt.args.rightFields)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SimpleCsv.LeftJoinOn() got = %v, want %v", got, tt.want)
			}
			if got1 != tt.want1 {
				t.Errorf("SimpleCsv.LeftJoinOn() got1 = %v, want %v", got1, tt.want1)
			}
		})
	}
}

func TestSimpleCsv_RightJoinOn(t *testing.T) {
	type args struct {
		other       SimpleCsv
		leftFields  []string
		rightFields []string
	}
	tests := []struct {
		name  string
		s     SimpleCsv
		args  args
		want  SimpleCsv
		want1 bool
	}{
		{
			name: "RightJoinOnKeepsAllRightRows",
			s: SimpleCsv{
				{"Country", "SKU", "Name"},
				{"PT", "A1", "Cork"},
				{"PT", "B2", "Wine"},
				{"ES", "C3", "Paella"},
			},
			args: args{
				other: SimpleCsv{
					{"Country", "Sku", "Price"},
					{"PT", "A1", "2.0"},
					{"FR", "D4", "1.0"},
				},
				leftFields:  []string{"Country", "SKU"},
				rightFields: []string{"Country", "Sku"},
			},
			want: SimpleCsv{
				{"Country", "SKU", "Name", "Price"},
				{"PT", "A1", "Cork", "2.0"},
				{"", "", "", "1.0"},
			},
			want1: true,
		},
		{
			name: "RightJoinOnHeaderOnlyLeft",
			s: SimpleCsv{
				{"Country", "SKU", "Name"},
			},
			args: args{
				other: SimpleCsv{
					{"Country", "Sku", "Price"},
					{"PT", "A1", "2.0"},
				},
				leftFields:  []string{"Country", "SKU"},
				rightFields: []string{"Country", "Sku"},
			},
			want: SimpleCsv{
				{"Country", "SKU", "Name", "Price"},
				{"", "", "", "2.0"},
			},
			want1: true,
		},
		{
			name: "RightJoinOnMissingLeftField",
			s: SimpleCsv{
				{"Country", "SKU", "Name"},
				{"PT", "A1", "Cork"},
			},
			args: args{
				other: SimpleCsv{
					{"Country", "Sku", "Price"},
					{"PT", "A1", "2.0"},
				},
				leftFields:  []string{"NoField", "SKU"},
				rightFields: []string{"Country", "Sku"},
			},
			want: SimpleCsv{
				{"Country", "SKU", "Name"},
				{"PT", "A1", "Cork"},
			},
			want1: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got1 := tt.s.RightJoinOn(tt.args.other, tt.args.leftFields, tt.args.rightFields)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SimpleCsv.RightJoinOn() got = %v, want %v", got, tt.want)
			}
			if got1 != tt.want1 {
				t.Errorf("SimpleCsv.RightJoinOn() got1 = %v, want %v", got1, tt.want1)
			}
		})
	}
}

func TestSimpleCsv_FullJoinOn(t *testing.T) {
	type args struct {
		other       SimpleCsv
		leftFields  []string
		rightFields []string
	}
	tests := []struct {
		name  string
		s     SimpleCsv
		args  args
		want  SimpleCsv
		want1 bool
	}{
		{
			name: "FullJoinOnMixed",
			s: SimpleCsv{
				{"Country", "SKU", "Name"},
				{"PT", "A1", "Cork"},
				{"PT", "B2", "Wine"},
				{"ES", "C3", "Paella"},
			},
			args: args{
				other: SimpleCsv{
					{"Country", "Sku", "Price"},
					{"PT", "A1", "2.0"},
					{"FR", "D4", "1.0"},
				},
				leftFields:  []string{"Country", "SKU"},
				rightFields: []string{"Country", "Sku"},
			},
			want: SimpleCsv{
				{"Country", "SKU", "Name", "Price"},
				{"PT", "A1", "Cork", "2.0"},
				{"PT", "B2", "Wine", ""},
				{"ES", "C3", "Paella", ""},
				{"", "", "", "1.0"},
			},
			want1: true,
		},
		{
			name: "FullJoinOnDuplicateKeys",
			s: SimpleCsv{
				{"Country", "SKU", "Name"},
				{"PT", "A1", "Cork"},
				{"PT", "A1", "Cork Extra"},
			},
			args: args{
				other: SimpleCsv{
					{"Country", "Sku", "Price"},
					{"PT", "A1", "2.0"},
					{"PT", "A1", "2.5"},
					{"FR", "D4", "1.0"},
				},
				leftFields:  []string{"Country", "SKU"},
				rightFields: []string{"Country", "Sku"},
			},
			want: SimpleCsv{
				{"Country", "SKU", "Name", "Price"},
				{"PT", "A1", "Cork", "2.0"},
				{"PT", "A1", "Cork", "2.5"},
				{"PT", "A1", "Cork Extra", "2.0"},
				{"PT", "A1", "Cork Extra", "2.5"},
				{"", "", "", "1.0"},
			},
			want1: true,
		},
		{
			name: "FullJoinOnHeaderOnlyOther",
			s: SimpleCsv{
				{"Country", "SKU", "Name"},
				{"PT", "A1", "Cork"},
			},
			args: args{
				other: SimpleCsv{
					{"Country", "Sku", "Price"},
				},
				leftFields:  []string{"Country", "SKU"},
				rightFields: []string{"Country", "Sku"},
			},
			want: SimpleCsv{
				{"Country", "SKU", "Name", "Price"},
				{"PT", "A1", "Cork", ""},
			},
			want1: true,
		},
		{
			name: "FullJoinOnHeaderCollision",
			s: SimpleCsv{
				{"Country", "SKU", "Name"},
				{"PT", "A1", "Cork"},
			},
			args: args{
				other: SimpleCsv{
					{"Country", "Sku", "Name"},
					{"PT", "A1", "Cork Again"},
				},
				leftFields:  []string{"Country", "SKU"},
				rightFields: []string{"Country", "Sku"},
			},
			want: SimpleCsv{
				{"Country", "SKU", "Name"},
				{"PT", "A1", "Cork"},
			},
			want1: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got1 := tt.s.FullJoinOn(tt.args.other, tt.args.leftFields, tt.args.rightFields)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SimpleCsv.FullJoinOn() got = %v, want %v", got, tt.want)
			}
			if got1 != tt.want1 {
				t.Errorf("SimpleCsv.FullJoinOn() got1 = %v, want %v", got1, tt.want1)
			}
		})
	}
}

func TestJoinOnSingleKeyEquivalentToJoin(t *testing.T) {
	s := SimpleCsv{
		{"ID", "Name"},
		{"1", "Ana"},
		{"2", "Bob"},
		{"3", "Cid"},
	}
	other := SimpleCsv{
		{"PersonID", "Age"},
		{"2", "7"},
		{"4", "40"},
	}

	viaOn, okOn := s.JoinOn(other, []string{"ID"}, []string{"PersonID"})
	viaJoin, okJoin := s.Join(other, "ID", "PersonID")
	if !okOn || !okJoin {
		t.Fatalf("JoinOn/Join ok = %v/%v, want true/true", okOn, okJoin)
	}
	if !reflect.DeepEqual(viaOn, viaJoin) {
		t.Errorf("JoinOn() = %v, want equal to Join() = %v", viaOn, viaJoin)
	}

	viaLeftOn, okLeftOn := s.LeftJoinOn(other, []string{"ID"}, []string{"PersonID"})
	viaLeft, okLeft := s.LeftJoin(other, "ID", "PersonID")
	if !okLeftOn || !okLeft {
		t.Fatalf("LeftJoinOn/LeftJoin ok = %v/%v, want true/true", okLeftOn, okLeft)
	}
	if !reflect.DeepEqual(viaLeftOn, viaLeft) {
		t.Errorf("LeftJoinOn() = %v, want equal to LeftJoin() = %v", viaLeftOn, viaLeft)
	}

	viaRightOn, okRightOn := s.RightJoinOn(other, []string{"ID"}, []string{"PersonID"})
	viaRight, okRight := s.RightJoin(other, "ID", "PersonID")
	if !okRightOn || !okRight {
		t.Fatalf("RightJoinOn/RightJoin ok = %v/%v, want true/true", okRightOn, okRight)
	}
	if !reflect.DeepEqual(viaRightOn, viaRight) {
		t.Errorf("RightJoinOn() = %v, want equal to RightJoin() = %v", viaRightOn, viaRight)
	}

	viaFullOn, okFullOn := s.FullJoinOn(other, []string{"ID"}, []string{"PersonID"})
	viaFull, okFull := s.FullJoin(other, "ID", "PersonID")
	if !okFullOn || !okFull {
		t.Fatalf("FullJoinOn/FullJoin ok = %v/%v, want true/true", okFullOn, okFull)
	}
	if !reflect.DeepEqual(viaFullOn, viaFull) {
		t.Errorf("FullJoinOn() = %v, want equal to FullJoin() = %v", viaFullOn, viaFull)
	}
}

func TestJoinOnSourcesUnchanged(t *testing.T) {
	s := SimpleCsv{{"Country", "SKU", "Name"}, {"PT", "A1", "Cork"}}
	other := SimpleCsv{{"Country", "Sku", "Price"}, {"PT", "A1", "2.0"}, {"FR", "D4", "1.0"}}
	sCopy := SimpleCsv{{"Country", "SKU", "Name"}, {"PT", "A1", "Cork"}}
	otherCopy := SimpleCsv{{"Country", "Sku", "Price"}, {"PT", "A1", "2.0"}, {"FR", "D4", "1.0"}}

	joined, ok := s.FullJoinOn(other, []string{"Country", "SKU"}, []string{"Country", "Sku"})
	if !ok {
		t.Fatalf("FullJoinOn() ok = false, want true")
	}
	if !reflect.DeepEqual(s, sCopy) {
		t.Errorf("FullJoinOn() modified the source csv: %v", s)
	}
	if !reflect.DeepEqual(other, otherCopy) {
		t.Errorf("FullJoinOn() modified the other csv: %v", other)
	}

	// mutating the result must not change the sources
	joined[0][0] = "CHANGED"
	joined[1][0] = "CHANGED"
	joined[1][3] = "CHANGED"
	if !reflect.DeepEqual(s, sCopy) {
		t.Errorf("mutating the join result changed the source csv: %v", s)
	}
	if !reflect.DeepEqual(other, otherCopy) {
		t.Errorf("mutating the join result changed the other csv: %v", other)
	}

	failed, ok := s.JoinOn(other, []string{"NoField", "SKU"}, []string{"Country", "Sku"})
	if ok {
		t.Fatalf("JoinOn() ok = true, want false for a missing field")
	}
	if !reflect.DeepEqual(failed, sCopy) {
		t.Errorf("JoinOn() = %v, want the unchanged csv %v", failed, sCopy)
	}
	failed[0][0] = "CHANGED"
	if !reflect.DeepEqual(s, sCopy) {
		t.Errorf("mutating failed JoinOn result changed source: %v", s)
	}
}
