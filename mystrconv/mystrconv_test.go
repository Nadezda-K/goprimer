package mystrconv_test

import (
	"goprimer/mystrconv"
	"math"
	"strconv"
	"testing"
)

// -----------------------------------------------------
//
//	Tests for FormatUint(u uint64, base int) (string, bool)
//
// -----------------------------------------------------
func TestFormatUint(t *testing.T) {
	tests := []struct {
		Name     string
		InputU   uint64
		wantBool bool
	}{
		{"Prime number", uint64(13), true},
		{"Zero", uint64(0), true},
		{"One", uint64(1), true},
		{"Alteranating 0101", uint64(0x5555555), true},
		{"Alteranating 1010", uint64(0xAAAAAAAA), true},
		{"MaxUint64", math.MaxUint64, true},
	}

	for _, tc := range tests {
		for base := 2; base < 37; base++ {
			got, gotBool := mystrconv.FormatUint(tc.InputU, base)
			want := strconv.FormatUint(tc.InputU, base)
			wantBool := tc.wantBool
			if got != want || gotBool != wantBool {
				t.Errorf("%s: FormatUint(%b,%d) ; want %s got %s,\n Bool: %v Error: %v\n",
					tc.Name, tc.InputU, base, want, got, tc.wantBool, gotBool)
			}
		}
	}
}

func TestFormatUint_BaseOutofRange(t *testing.T) {
	tests := []struct {
		Name      string
		InputBase int
		want      string
		wantBool  bool
	}{
		{"Zero", 0, "", false},
		{"Lower than 2", 1, "", false},
		{"Bigger than 36", 37, "", false},
		{"Bigger than 36", 100, "", false},
	}

	input := uint64(13)
	for _, tc := range tests {
		got, gotBool := mystrconv.FormatUint(input, tc.InputBase)
		want := tc.want
		wantBool := tc.wantBool
		if got != want || gotBool != wantBool {
			t.Errorf("%s: FormatUint(%b,%d) ; want %s got %s,\n Bool: %v Error: %v\n",
				tc.Name, input, tc.InputBase, want, got, tc.wantBool, gotBool)
		}
	}

}

// -----------------------------------------------------
//
//	Tests for FormatInt(i int64, base int) (string, bool)
//
// -----------------------------------------------------
func TestFormatInt(t *testing.T) {
	tests := []struct {
		Name     string
		Input    int64
		wantBool bool
	}{
		{"Prime number", int64(13), true},
		{"Negative", int64(-13), true},
		{"Zero", int64(0), true},
		{"One", int64(1), true},
		{"MaxInt64", math.MaxInt64, true},
		{"MinInt64", math.MinInt64, true},
		//{"Overflow", ??, false},
	}

	for _, tc := range tests {
		for base := 2; base < 37; base++ {
			got, gotBool := mystrconv.FormatInt(tc.Input, base)
			want := strconv.FormatInt(tc.Input, base)
			wantBool := tc.wantBool
			if got != want || gotBool != wantBool {
				t.Errorf("%s: FormatInt(%b,%d) ; want %s got %s,\n Bool: %v Error: %v\n",
					tc.Name, tc.Input, base, want, got, tc.wantBool, gotBool)
			}
		}
	}
}

func TestFormatInt_BaseOutofRange(t *testing.T) {
	tests := []struct {
		Name      string
		InputBase int
		want      string
		wantBool  bool
	}{
		{"Zero", 0, "", false},
		{"Lower than 2", 1, "", false},
		{"Bigger than 36", 37, "", false},
		{"Bigger than 36", 100, "", false},
	}

	input := int64(13)
	for _, tc := range tests {
		got, gotBool := mystrconv.FormatInt(input, tc.InputBase)
		want := tc.want
		wantBool := tc.wantBool
		if got != want || gotBool != wantBool {
			t.Errorf("%s: FormatInt(%b,%d) ; want %s got %s,\n Bool: %v Error: %v\n",
				tc.Name, input, tc.InputBase, want, got, tc.wantBool, gotBool)
		}
	}
}

// -----------------------------------------------------
//
//	Tests for ParseUint(s string, base int, bitSize int) (uint64, bool)
//
// -----------------------------------------------------
func TestParseUint(t *testing.T) {
	tests := []struct {
		Name  string
		Input string
	}{
		{"Prime number", "13"},
		{"Empty", ""},
		{"Zero", "0"},
		{"One", "1"},
		{"MaxUint64", strconv.FormatUint(math.MaxUint64, 10)},
		{"MaxInt64", strconv.FormatUint(math.MaxInt64, 10)},
		//Intra tests
		{"42", "42"},
		{"ff", "ff"},
		{"FF", "FF"},
		{"-1", "-1"},
		{"256", "256"},
		{"1_000", "1_000"},
		{"1 ", "1 "},
		{"0x1f", "0x1f"},
	}

	for _, tc := range tests {
		for base := 2; base < 40; base++ {
			for bitSize := 1; bitSize < 70; bitSize++ {
				got, gotBool := mystrconv.ParseUint(tc.Input, base, bitSize)
				want, error := strconv.ParseUint(tc.Input, base, bitSize)
				wantBool := true
				if error != nil {
					want = 0
					wantBool = false
				}
				if got != want || gotBool != wantBool {
					t.Errorf("%s: ParseUint(%s,%d,%d) ; want %s got %s,\n Bool: %v Error: %v\n",
						tc.Name, tc.Input, base, bitSize,
						strconv.FormatUint(want, 10), strconv.FormatUint(got, 10),
						wantBool, gotBool)
				}
			}
		}
	}
}

// -----------------------------------------------------
//
//	Tests for Atoi(s string) (int, bool)
//
// -----------------------------------------------------
func TestAtoi(t *testing.T) {
	tests := []struct {
		Name  string
		Input string
	}{
		{"Prime number", "13"},
		{"Empty", ""},
		{"Zero", "0"},
		{"One", "1"},
		{"Float", "4.2"},
		{"Character", "-"},
		{"MaxUint64", strconv.FormatUint(math.MaxUint64, 10)},
		{"MaxInt64", strconv.FormatUint(math.MaxInt64, 10)},
		{"-9223372036854775808", "-9223372036854775808"},
		{"9223372036854775808", "9223372036854775808"},
		//Intra tests
		{"42", "42"},
		{"-42", "42"},
		{"+42", "42"},
		{"ff", "ff"},
		{"FF", "FF"},
		{"-1", "-1"},
		{"256", "256"},
		{"1_000", "1_000"},
		{"1 ", "1 "},
		{"0x1f", "0x1f"},
	}

	for _, tc := range tests {
		got, gotBool := mystrconv.Atoi(tc.Input)
		want, error := strconv.Atoi(tc.Input)
		wantBool := true
		if error != nil {
			want = 0
			wantBool = false
		}
		if got != want || gotBool != wantBool {
			t.Errorf("%s: Atoi(%s) ; want %d got %d,\n Bool: %v Error: %v\n",
				tc.Name, tc.Input,
				want, got,
				wantBool, gotBool)
		}
	}

}
