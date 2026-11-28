package myunicode_test

import (
	"goprimer/myunicode"
	"testing"
	"unicode"
)

// for test run the loop trhough -255 <=r<=255 for all functions

// --------------------------------------------------------
// func IsDigit(r rune) bool {
// --------------------------------------------------------
func TestIsDigit(t *testing.T) {
	for i := -255; i < 256; i++ {
		input := rune(i)
		got := myunicode.IsDigit(input)
		want := unicode.IsDigit(input)
		if got != want {
			t.Errorf("%c: IsDigit(%d) = %v; want %v", input, input, got, want)
		}
	}
}

// --------------------------------------------------------
// func IsLetter(r rune) bool {
// --------------------------------------------------------
func TestIsLetter(t *testing.T) {
	for i := -255; i < 256; i++ {
		input := rune(i)
		got := myunicode.IsLetter(input)
		want := unicode.IsLetter(input)
		if i >= 128 || i <= -128 {
			want = false
		}
		if got != want {
			t.Errorf("%c: IsLetter(%d) = %v; want %v", input, input, got, want)
		}
	}
}

// --------------------------------------------------------
// func IsSpace(r rune) bool {
// --------------------------------------------------------
func TestIsSpace(t *testing.T) {
	for i := -255; i < 256; i++ {
		input := rune(i)
		got := myunicode.IsSpace(input)
		want := unicode.IsSpace(input)
		if i >= 128 || i <= -128 {
			want = false
		}
		if got != want {
			t.Errorf("%c: IsSpace(%d) = %v; want %v", input, input, got, want)
		}
	}
}

// --------------------------------------------------------
// func IsUpper(r rune) bool {
// --------------------------------------------------------
func TestIsUpper(t *testing.T) {
	for i := -255; i < 256; i++ {
		input := rune(i)
		got := myunicode.IsUpper(input)
		want := unicode.IsUpper(input)
		if i >= 128 || i <= -128 {
			want = false
		}
		if got != want {
			t.Errorf("%c: IsUpper(%d) = %v; want %v", input, input, got, want)
		}
	}
}

// --------------------------------------------------------
// func IsLower(r rune) bool {
// --------------------------------------------------------
func TestIsLower(t *testing.T) {
	for i := -255; i < 256; i++ {
		input := rune(i)
		got := myunicode.IsLower(input)
		want := unicode.IsLower(input)
		if i >= 128 || i <= -128 {
			want = false
		}
		if got != want {
			t.Errorf("%c: IsLower(%d) = %v; want %v", input, input, got, want)
		}
	}
}

// --------------------------------------------------------
// func IsPunct(r rune) bool {
// --------------------------------------------------------
func TestIsPunct(t *testing.T) {
	for i := -255; i < 256; i++ {
		input := rune(i)
		got := myunicode.IsPunct(input)
		want := false
		if !myunicode.IsControl(input) &&
			!myunicode.IsDigit(input) &&
			!myunicode.IsLetter(input) &&
			!myunicode.IsSpace(input) {
			want = true
			if i >= 128 || i < 0 {
				want = false
			}
		}
		if got != want {
			t.Errorf("%c: IsPunct(%d) = %v; want %v", input, input, got, want)
		}
	}
}

// --------------------------------------------------------
// func IsControl(r rune) bool {
// --------------------------------------------------------
func TestIsControl(t *testing.T) {
	for i := -255; i < 256; i++ {
		input := rune(i)
		got := myunicode.IsControl(input)
		want := unicode.IsControl(input)
		if i >= 128 || i <= -128 {
			want = false
		}
		if got != want {
			t.Errorf("%c: IsControl(%d) = %v; want %v", input, input, got, want)
		}
	}
}

// --------------------------------------------------------
// func ToUpper(r rune) rune {
// --------------------------------------------------------
func TestToUpper(t *testing.T) {
	for i := -128; i < 128; i++ {
		input := rune(i)
		got := myunicode.ToUpper(input)
		want := unicode.ToUpper(input)
		if got != want {
			t.Errorf("%c: ToUpper(%d) = %v; want %v", input, input, got, want)
		}
	}
}

// --------------------------------------------------------
// func ToLower(r rune) rune {
// --------------------------------------------------------
func TestToLower(t *testing.T) {
	for i := -128; i < 128; i++ {
		input := rune(i)
		got := myunicode.ToLower(input)
		want := unicode.ToLower(input)
		if got != want {
			t.Errorf("%c: ToLower(%d) = %v; want %v", input, input, got, want)
		}
	}
}
