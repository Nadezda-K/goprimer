package mybits_test

import (
	"goprimer/mybits"
	"math"
	"math/bits"
	"math/rand"
	"testing"
)

// -----------------------------------------------------
//
//	Tests for OnesCount32()
//
// -----------------------------------------------------
func TestOnesCount32(t *testing.T) {
	tests := []struct {
		Name  string
		Input uint32
	}{
		{"Prime number", uint32(13)},
		{"Zero", 0},
		{"One", uint32(1)},
		{"Alteranating 0101", 0x5555555},
		{"Alteranating 1010", 0xAAAAAAAA},
		{"Highest bit only", 1 << 31},
		{"Lowest bit only", 1},
		{"Largest", uint32(math.MaxUint32)},
		{"Smallest", 0},
	}

	for _, tc := range tests {
		got := mybits.OnesCount32(tc.Input)
		want := bits.OnesCount32(tc.Input)
		if got != want {
			t.Errorf("%s: OnesCount32(%032b) = %v; want %v", tc.Name, uint(tc.Input), got, want)
		}
	}
}

func TestOnesCount32_Random(t *testing.T) {
	rng := rand.New(rand.NewSource(35))
	for i := 0; i < 1000; i++ {
		input := rng.Uint32()
		want := bits.OnesCount32(input)
		got := mybits.OnesCount32(input)
		if got != want {
			t.Errorf("%s: OnesCount32(%032b) = %v; want %v", "Random", input, got, want)
		}
	}
}

// -----------------------------------------------------
//
//	Tests for Lent32()
//
// -----------------------------------------------------
func TestLen32(t *testing.T) {
	tests := []struct {
		Name  string
		Input uint32
	}{
		{"Prime number", uint32(13)},
		{"Zero", 0},
		{"One", uint32(1)},
		{"Alteranating 0101", 0x5555555},
		{"Alteranating 1010", 0xAAAAAAAA},
		{"Highest bit only", 1 << 31},
		{"Lowest bit only", 1},
		{"Largest", uint32(math.MaxUint32)},
		{"Smallest", 0},
	}

	for _, tc := range tests {
		got := mybits.Len32(tc.Input)
		want := bits.Len32(tc.Input)
		if got != want {
			t.Errorf("%s: Len32(%032b) = %v; want %v", tc.Name, uint(tc.Input), got, want)
		}
	}
}

func TestLen32_Random(t *testing.T) {
	rng := rand.New(rand.NewSource(35))
	for i := 0; i < 1000; i++ {
		input := rng.Uint32()
		want := bits.Len32(input)
		got := mybits.Len32(input)
		if got != want {
			t.Errorf("%s: Len32(%032b) = %v; want %v", "Random", input, got, want)
		}
	}
}

// -----------------------------------------------------
//
//	Tests for RotateLeft32()
//
// -----------------------------------------------------
func TestRotateLeft32(t *testing.T) {
	tests := []struct {
		Name  string
		Input uint32
	}{
		{"Prime number", uint32(13)},
		{"Zero", 0},
		{"One", uint32(1)},
		{"Alteranating 0101", 0x5555555},
		{"Alteranating 1010", 0xAAAAAAAA},
		{"Highest bit only", 1 << 31},
		{"Lowest bit only", 1},
		{"Largest", uint32(math.MaxUint32)},
		{"Smallest", 0},
	}

	tests_shift := []struct {
		Name  string
		Shift int
	}{
		{"Positive", 10},
		{"Negative", -7},
		{"Greater than 32", 42},
	}

	for _, tc := range tests {
		for _, ts := range tests_shift {
			got := mybits.RotateLeft32(tc.Input, ts.Shift)
			want := bits.RotateLeft32(tc.Input, ts.Shift)
			if got != want {
				t.Errorf("Case - %s, Shift - %s: RotateLeft32(%032b, %d) = %v; want %v", tc.Name, ts.Name, tc.Input, ts.Shift, got, want)
			}
		}
	}
}

func TestRotateLeft32_Random(t *testing.T) {
	rng := rand.New(rand.NewSource(35))
	rng_shift := rand.New(rand.NewSource(42))
	for i := 0; i < 1000; i++ {
		for j := 0; j < 10; j++ {
			input := rng.Uint32()
			shift := rng_shift.Int()
			got := mybits.RotateLeft32(input, shift)
			want := bits.RotateLeft32(input, shift)
			if got != want {
				t.Errorf("%s: RotateLeft32(%032b,%d) = %v; want %v", "Random", input, shift, got, want)
			}

			shift = -shift
			got = mybits.RotateLeft32(input, shift)
			want = bits.RotateLeft32(input, shift)
			if got != want {
				t.Errorf("%s: RotateLeft32(%032b,%d) = %v; want %v", "Negative Random", input, shift, got, want)
			}
		}
	}
}

// -----------------------------------------------------
//
//	Tests for Reverse32()
//
// -----------------------------------------------------
func TestReverse32(t *testing.T) {
	tests := []struct {
		Name  string
		Input uint32
	}{
		{"Prime number", uint32(13)},
		{"Zero", 0},
		{"One", uint32(1)},
		{"Alteranating 0101", 0x5555555},
		{"Alteranating 1010", 0xAAAAAAAA},
		{"Highest bit only", 1 << 31},
		{"Lowest bit only", 1},
		{"Largest", uint32(math.MaxUint32)},
		{"Smallest", 0},
	}

	for _, tc := range tests {
		got := mybits.Reverse32(tc.Input)
		want := bits.Reverse32(tc.Input)
		if got != want {
			t.Errorf("%s: Reverse32(%032b) = %v; want %v", tc.Name, uint(tc.Input), got, want)
		}
	}
}

func TestReverse32_Random(t *testing.T) {
	rng := rand.New(rand.NewSource(35))
	for i := 0; i < 1000; i++ {
		input := rng.Uint32()
		want := bits.Reverse32(input)
		got := mybits.Reverse32(input)
		if got != want {
			t.Errorf("%s: Reverse32(%032b) = %v; want %v", "Random", input, got, want)
		}
	}
}

// -----------------------------------------------------
//
//	Tests for ReverseBytes32()
//
// -----------------------------------------------------
func TestReverseBytes32(t *testing.T) {
	tests := []struct {
		Name  string
		Input uint32
	}{
		{"Prime number", uint32(13)},
		{"Zero", 0},
		{"One", uint32(1)},
		{"Alteranating 0101", 0x5555555},
		{"Alteranating 1010", 0xAAAAAAAA},
		{"Highest bit only", 1 << 31},
		{"Lowest bit only", 1},
		{"Largest", uint32(math.MaxUint32)},
		{"Smallest", 0},
	}

	for _, tc := range tests {
		got := mybits.ReverseBytes32(tc.Input)
		want := bits.ReverseBytes32(tc.Input)
		if got != want {
			t.Errorf("%s: ReverseBytes32(%032b) = %v; want %v", tc.Name, uint(tc.Input), got, want)
		}
	}
}

func TestReverseBytes32_Random(t *testing.T) {
	rng := rand.New(rand.NewSource(35))
	for i := 0; i < 1000; i++ {
		input := rng.Uint32()
		want := bits.ReverseBytes32(input)
		got := mybits.ReverseBytes32(input)
		if got != want {
			t.Errorf("%s: ReverseBytes32(%032b) = %v; want %v", "Random", input, got, want)
		}
	}
}
