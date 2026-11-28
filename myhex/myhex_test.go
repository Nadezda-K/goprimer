package myhex_test

import (
	"bytes"
	"encoding/hex"
	"goprimer/myhex"
	"testing"
)

// -----------------------------------------------------
//
//	Tests for Encode()
//
// -----------------------------------------------------
func TestEncode(t *testing.T) {
	tests := []struct {
		Name  string
		Input []byte
	}{
		{"Example", []byte{0xDE, 0xAD}},
		{"Empty", []byte{}},
		{"Nil", nil},
		{"Single bit", []byte{0xAD}},
		{"All zeros", []byte{0x00, 0x00, 0x00, 0x00, 0x00}},
		{"Max bits", []byte{0xFF, 0xFF, 0xFF, 0xFF, 0xFF}},
		{"Case sensitivity", []byte{0x0A, 0x0B, 0x0C, 0x0D, 0x0E, 0x0F,
			0x0a, 0x0b, 0x0c, 0x0d, 0x0e, 0x0f}},
		{"Nibble Cross-Over Boundaries", []byte{0x0F, 0xF0}},
		{"Full Range", makeFullRange()},
		// {"Large slice", ???},
	}

	for _, tc := range tests {
		got := string(myhex.Encode(tc.Input))
		want := hex.EncodeToString(tc.Input)
		if got != want {
			t.Errorf("%s: Encode(%x) = %v; want %v", tc.Name, tc.Input, got, want)
		}
	}
}

func makeFullRange() []byte {
	b := make([]byte, 256)
	for i := 0; i < 256; i++ {
		b[i] = byte(i)
	}
	return b
}

// -----------------------------------------------------
//
//	Tests for Dencode()
//
// -----------------------------------------------------
func TestDecode(t *testing.T) {
	tests := []struct {
		Name  string
		Input []byte
	}{
		{"Example", []byte("dead")},
		{"Empty", []byte{}},
		{"Nil", nil},
		{"Single bit", []byte("a")},
		{"Outside of boundaries_2", []byte("zz")}, // why it pass and "Outside of boundaries" don't?
		{"Case sensitivity", []byte("AaBbCcDdEeFf")},
	}

	for _, tc := range tests {
		got, gotBool := myhex.Decode(tc.Input)
		want, wantError := hex.DecodeString(string(tc.Input))
		isEqual := bytes.Equal(got, want)
		if !isEqual || (wantError != nil && gotBool != false) {
			t.Errorf("%s: Decode(%c) = %c; want %c,\n Bool: %v Error: %v\n", tc.Name, tc.Input, got, want, gotBool, wantError)
		}
	}
}

func TestDecodeSpecialCases(t *testing.T) {
	tests := []struct {
		Name  string
		Input []byte
		Want  []byte
	}{
		{"Odd length", []byte("abc"), nil},
		{"Outside of boundaries", []byte("abcx"), nil},
		{"Special charaters", []byte("ad/a"), nil},
	}

	for _, tc := range tests {
		got, gotBool := myhex.Decode(tc.Input)
		want := tc.Want
		_, wantError := hex.DecodeString(string(tc.Input))
		isEqual := bytes.Equal(got, want)
		if !isEqual || (wantError != nil && gotBool != false) {
			t.Errorf("%s: Decode(%c) = %c; want %c,\n Bool: %v Error: %v\n", tc.Name, tc.Input, got, want, gotBool, wantError)
		}
	}
}
