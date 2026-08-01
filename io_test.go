package simplecsv

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestCreateEmptyCsv(t *testing.T) {
	type args struct {
		columnNames []string
	}
	tests := []struct {
		name    string
		args    args
		want    SimpleCsv
		wantErr bool
	}{
		{name: "CreateEmptyCsv",
			want: SimpleCsv{{"Ann", "Ban", "Cann"}},
			args: args{columnNames: []string{"Ann", "Ban", "Cann"}},
		},
		{name: "CreateEmptyCsvDuplicateHeaders",
			args:    args{columnNames: []string{"Ann", "Ban", "Ann"}},
			wantErr: true,
		},
		{name: "CreateEmptyCsvNoHeaders",
			args:    args{columnNames: []string{}},
			wantErr: true,
		},
		{name: "CreateEmptyCsvNilHeaders",
			args:    args{columnNames: nil},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := CreateEmptyCsv(tt.args.columnNames)
			if (err != nil) != tt.wantErr {
				t.Errorf("CreateEmptyCsv() err = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				if got != nil {
					t.Errorf("CreateEmptyCsv() csv = %v, want nil on error", got)
				}
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("CreateEmptyCsv() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCreateEmpyCsvMatchesCreateEmptyCsv(t *testing.T) {
	// CreateEmpyCsv is deprecated but must keep working like CreateEmptyCsv
	columnNames := []string{"Ann", "Ban", "Cann"}
	got, err := CreateEmpyCsv(columnNames)
	if err != nil {
		t.Fatalf("CreateEmpyCsv() unexpected error = %v", err)
	}
	want, err := CreateEmptyCsv(columnNames)
	if err != nil {
		t.Fatalf("CreateEmptyCsv() unexpected error = %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("CreateEmpyCsv() = %v, want %v", got, want)
	}
	columnNames[0] = "MUTATED"
	if got[0][0] != "Ann" {
		t.Errorf("mutating the input slice changed the csv headers: %v", got[0])
	}
}

func TestMustCreateEmptyCsv(t *testing.T) {
	headers := []string{"Age", "Gender"}
	got := MustCreateEmptyCsv(headers)
	want := SimpleCsv{{"Age", "Gender"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("MustCreateEmptyCsv() = %v, want %v", got, want)
	}
	headers[0] = "MUTATED"
	if got[0][0] != "Age" {
		t.Errorf("mutating the input slice changed the csv headers: %v", got[0])
	}
}

func TestMustCreateEmptyCsvPanics(t *testing.T) {
	tests := []struct {
		name    string
		headers []string
	}{
		{name: "NoHeaders", headers: []string{}},
		{name: "NilHeaders", headers: nil},
		{name: "DuplicateHeaders", headers: []string{"Ann", "Ban", "Ann"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				r := recover()
				if r == nil {
					t.Errorf("MustCreateEmptyCsv(%v) did not panic", tt.headers)
					return
				}
				msg, ok := r.(error)
				if !ok {
					t.Errorf("MustCreateEmptyCsv(%v) panic = %v (%T), want error", tt.headers, r, r)
					return
				}
				if !strings.HasPrefix(msg.Error(), "simplecsv:") {
					t.Errorf("MustCreateEmptyCsv(%v) panic = %q, want prefix simplecsv:", tt.headers, msg.Error())
				}
			}()
			_ = MustCreateEmptyCsv(tt.headers)
		})
	}
}

func TestReadCsvFile(t *testing.T) {
	type args struct {
		filename string
	}
	tests := []struct {
		name  string
		args  args
		want  SimpleCsv
		want1 bool
	}{
		{name: "ReadCsvFile1", args: args{filename: "testdata/small.csv"},
			want: SimpleCsv{
				{"Nome", "Email", "Telefono"},
				{"Osvaldo", "osvaldo@test.com", "111"},
				{"Isabel", "isabel@test.com", "222"},
				{"Carlos", "carlos@test.com", "333"},
				{"Marisa", "marisa@test.com", "444"},
			},
			want1: true,
		},
		{name: "ReadCsvFile2", args: args{filename: "doesntexist.csv"},
			want1: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got1 := ReadCsvFile(tt.args.filename)
			if got1 != tt.want1 {
				t.Errorf("ReadCsvFile() got1 = %v, want %v", got1, tt.want1)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ReadCsvFile() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestReadCsvStripsBOM(t *testing.T) {
	read := func(input string) (SimpleCsv, error) {
		return ReadCsv(strings.NewReader(input), ',')
	}
	runBOMStrippingTests(t, read)
}

func TestReadCsvLimitStripsBOM(t *testing.T) {
	read := func(input string) (SimpleCsv, error) {
		return ReadCsvLimit(strings.NewReader(input), ',', 0, 0)
	}
	runBOMStrippingTests(t, read)
}

func runBOMStrippingTests(t *testing.T, read func(string) (SimpleCsv, error)) {
	tests := []struct {
		name    string
		input   string
		want    SimpleCsv
		wantErr bool
	}{
		{name: "BomStrippedFromFirstHeaderCell",
			input: "\ufeffid,name\n1,Alice\n",
			want:  SimpleCsv{{"id", "name"}, {"1", "Alice"}},
		},
		{name: "NoBom",
			input: "id,name\n1,Alice\n",
			want:  SimpleCsv{{"id", "name"}, {"1", "Alice"}},
		},
		{name: "BomWithHeaderOnlyCsv",
			input: "\ufeffid,name\n",
			want:  SimpleCsv{{"id", "name"}},
		},
		{name: "BomInDataRowsUntouched",
			input: "\ufeffid,name\n\ufeff1,Alice\n",
			want:  SimpleCsv{{"id", "name"}, {"\ufeff1", "Alice"}},
		},
		{name: "BomInLaterHeaderCellsUntouched",
			input: "id,\ufeffname\n1,Alice\n",
			want:  SimpleCsv{{"id", "\ufeffname"}, {"1", "Alice"}},
		},
		{name: "BomOnly",
			input: "\ufeff",
			want:  SimpleCsv{{""}},
		},
		{name: "BomStrippedBeforeDuplicateCheck",
			input:   "\ufeffid,id\n1,2\n",
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := read(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("read() err = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				if got != nil {
					t.Errorf("read() csv = %v, want nil on error", got)
				}
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("read() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestReadCsvFileWithBOM(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bom.csv")
	// UTF-8 BOM bytes (EF BB BF) followed by the csv, like an Excel export.
	content := append([]byte{0xEF, 0xBB, 0xBF}, []byte("id,name\n1,Alice\n")...)
	if err := os.WriteFile(path, content, 0600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	got, err := ReadCsvFileE(path)
	if err != nil {
		t.Fatalf("ReadCsvFileE() unexpected error = %v", err)
	}
	want := SimpleCsv{{"id", "name"}, {"1", "Alice"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ReadCsvFileE() = %v, want %v", got, want)
	}
	if got.GetHeaderPosition("id") == -1 {
		t.Errorf("field lookup on a BOM file failed: %v", got[0])
	}
}

func TestReadCsvLimit(t *testing.T) {
	input := "A,B\n1,2\n3,4\n"
	want := SimpleCsv{{"A", "B"}, {"1", "2"}, {"3", "4"}}

	got, err := ReadCsvLimit(strings.NewReader(input), ',', 3, int64(len(input)))
	if err != nil {
		t.Fatalf("ReadCsvLimit() unexpected error = %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ReadCsvLimit() = %v, want %v", got, want)
	}

	if got, err := ReadCsvLimit(strings.NewReader(input), ',', 2, int64(len(input))); err == nil {
		t.Errorf("ReadCsvLimit() csv = %v, want a record-limit error", got)
	} else if got != nil {
		t.Errorf("ReadCsvLimit() csv = %v, want nil on a record-limit error", got)
	}

	if got, err := ReadCsvLimit(strings.NewReader(input), ',', 3, int64(len(input)-1)); err == nil {
		t.Errorf("ReadCsvLimit() csv = %v, want a byte-limit error", got)
	} else if got != nil {
		t.Errorf("ReadCsvLimit() csv = %v, want nil on a byte-limit error", got)
	}

	got, err = ReadCsvLimit(strings.NewReader(input), ',', 0, 0)
	if err != nil {
		t.Fatalf("ReadCsvLimit() with disabled limits unexpected error = %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ReadCsvLimit() with disabled limits = %v, want %v", got, want)
	}

	if _, err := ReadCsvLimit(strings.NewReader(input), ',', -1, 0); err == nil {
		t.Errorf("ReadCsvLimit() expected an error for a negative record limit")
	}
	if _, err := ReadCsvLimit(strings.NewReader(input), ',', 0, -1); err == nil {
		t.Errorf("ReadCsvLimit() expected an error for a negative byte limit")
	}
}

func TestWriteToInvalidDelimiter(t *testing.T) {
	s := SimpleCsv{{"A"}, {"1"}}
	for _, delim := range []rune{'"', '\n', '\r'} {
		var out bytes.Buffer
		err := s.WriteTo(&out, delim)
		if err == nil {
			t.Errorf("WriteTo(delim=%q) err = nil, want error", delim)
		}
		if out.Len() != 0 {
			t.Errorf("WriteTo(delim=%q) wrote %q, want empty", delim, out.String())
		}
	}
}

func TestWriteCsvFileCommaInvalidDelimiterLeavesFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out.csv")
	const original = "keep-me\n"
	if err := os.WriteFile(path, []byte(original), 0600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	err := (SimpleCsv{{"A"}, {"1"}}).WriteCsvFileComma(path, '"')
	if err == nil {
		t.Fatalf("WriteCsvFileComma() err = nil, want error")
	}
	data, rerr := os.ReadFile(path)
	if rerr != nil {
		t.Fatalf("ReadFile: %v", rerr)
	}
	if string(data) != original {
		t.Errorf("destination = %q, want unchanged %q", data, original)
	}
}

func TestSimpleCsv_WriteCsvFile(t *testing.T) {
	outputPath := filepath.Join(t.TempDir(), "small.csv")

	type args struct {
		filename string
	}
	tests := []struct {
		name string
		s    SimpleCsv
		args args
		want bool
	}{
		{name: "WriteCsvFile1",
			args: args{filename: outputPath},
			want: true,
			s: SimpleCsv{
				{"Nome", "Email", "Telefono"},
				{"Osvaldo", "osvaldo@test.com", "111"},
				{"Isabel", "isabel@test.com", "222"},
				{"Carlos", "carlos@test.com", "333"},
				{"Marisa", "marisa@test.com", "444"},
			},
		},
		{name: "WriteCsvFile2",
			args: args{filename: ""},
			want: false,
			s:    SimpleCsv{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.s.WriteCsvFile(tt.args.filename); got != tt.want {
				t.Errorf("SimpleCsv.WriteCsvFile() = %v, want %v", got, tt.want)
			}
			if !tt.want {
				return
			}
			got, ok := ReadCsvFile(tt.args.filename)
			if !ok {
				t.Fatalf("ReadCsvFile() after WriteCsvFile() ok = false, want true")
			}
			if !reflect.DeepEqual(got, tt.s) {
				t.Errorf("round-trip after WriteCsvFile() = %v, want %v", got, tt.s)
			}
		})
	}
}
