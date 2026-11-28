package myutf8_test

import (
	"bytes"
	"goprimer/myutf8"
	"testing"
	"unicode/utf8"
)

// for test run the loop trhough -255 <=r<=255 for all functions

// --------------------------------------------------------
// func ValidRune(r rune) bool  {
// --------------------------------------------------------
func TestValidRune(t *testing.T) {
	for i := -5; i < 0x11ffff; i++ {
		input := rune(i)
		got := myutf8.ValidRune(input)
		want := utf8.ValidRune(input)
		if got != want {
			t.Errorf("%c: ValidRune(%d) = %v; want %v", input, input, got, want)
		}
	}
}

// --------------------------------------------------------
// func RuneLen(r rune) int  {
// --------------------------------------------------------
func TestRuneLen(t *testing.T) {
	for i := -5; i < 0x11ffff; i++ {
		input := rune(i)
		got := myutf8.RuneLen(input)
		want := utf8.RuneLen(input)
		if got != want {
			t.Errorf("%c: RuneLen(%d) = %v; want %v", input, input, got, want)
		}
	}
}

// --------------------------------------------------------
// EncodeRune(p []byte, r rune) (int, bool) {
// --------------------------------------------------------
func TestEncodeRune(t *testing.T) {
	tests := []struct {
		Name      string
		InputBuf  []byte
		InputRune rune
		WantInt   int
		WantBool  bool
	}{
		{"A, 1", make([]byte, 1), 'A', 1, true},
		{"7, 1", make([]byte, 1), '7', 1, true},
		{"λ, 2", make([]byte, 2), 'λ', 2, true},
		{"я, 2", make([]byte, 2), 'я', 2, true},
		{"世, 3", make([]byte, 3), '世', 3, true},
		{"日, 3", make([]byte, 3), '日', 3, true},
		{"😀, 4", make([]byte, 4), '😀', 4, true},
		{"A, 2", make([]byte, 2), 'A', 1, true},
		{"7, 3", make([]byte, 3), '7', 1, true},
		{"λ, 3", make([]byte, 3), 'λ', 2, true},
		{"я, 4", make([]byte, 4), 'я', 2, true},
		{"世, 4", make([]byte, 4), '世', 3, true},
		{"日, 4", make([]byte, 4), '日', 3, true},
		{"😀, 5", make([]byte, 5), '😀', 4, true},
		{"A, 0", make([]byte, 0), 'A', 0, false},
		{"7, 0", make([]byte, 0), '7', 0, false},
		{"λ, 1", make([]byte, 1), 'λ', 0, false},
		{"я, 1", make([]byte, 1), 'я', 0, false},
		{"世, 2", make([]byte, 2), '世', 0, false},
		{"日, 2", make([]byte, 2), '日', 0, false},
		{"😀, 2", make([]byte, 2), '😀', 0, false},
		{"😀, 0", make([]byte, 0), '😀', 0, false},
		{"Zero, 4", make([]byte, 4), 0x00, 1, true},
		{"Max, 4", make([]byte, 4), 0x10FFFF, 4, true},
		{"Invalid, 4", make([]byte, 4), 0x110000, 3, true},
	}

	for _, tc := range tests {
		got, gotBool := myutf8.EncodeRune(tc.InputBuf, tc.InputRune)
		want, wantBool := tc.WantInt, tc.WantBool
		if got != want || gotBool != wantBool {
			t.Errorf("%s: EncodeRune = %v; want %v, = %v; want %v",
				tc.Name, got, want, gotBool, wantBool)
		}
	}
}

// --------------------------------------------------------
// func AppendRune(p []byte, r rune) []byte  {
// --------------------------------------------------------
func TestAppendRune(t *testing.T) {
	tests := []struct {
		Name      string
		InputBuf  []byte
		InputRune rune
	}{
		{"Append to nil/empty slice", nil, 'A'},
		{"Append 3-byte character to existing data", []byte("Hello, "), '世'},
		{"Append 4-byte emoji to existing data", []byte{0x01, 0x02}, '😀'},
		{"Append zero", []byte{0x01, 0x02}, 0x00},
		{"Append maximal", []byte{0x01, 0x02}, 0x10FFFF},
		{"Append zero", nil, 0x00},
		{"Append maximal", nil, 0x10FFFF},
		{"Append invalid", []byte{0x01, 0x02}, 0x110000},
	}

	for _, tc := range tests {
		got := myutf8.AppendRune(tc.InputBuf, tc.InputRune)
		want := utf8.AppendRune(tc.InputBuf, tc.InputRune)
		if !bytes.Equal(got, want) {
			t.Errorf("%s: AppendRune() = %v; want %v", tc.Name, got, want)
		}
	}
}
