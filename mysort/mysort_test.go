package mysort_test

import (
	"goprimer/mysort"
	"math"
	"slices"
	"testing"
)

func TestInts(t *testing.T) {
	tests := []struct {
		name  string
		input []int
		want  []int
	}{
		{"nil slice", nil, nil},
		{"empty slice", []int{}, []int{}},
		{"single element", []int{5}, []int{5}},
		{"two elements", []int{9, 2}, []int{2, 9}},
		{"already sorted", []int{1, 2, 3, 4, 5}, []int{1, 2, 3, 4, 5}},
		{"reverse sorted", []int{5, 4, 3, 2, 1}, []int{1, 2, 3, 4, 5}},
		{"odd length random", []int{12, 3, 7, 1, 9, 4, 8}, []int{1, 3, 4, 7, 8, 9, 12}},
		{"with duplicates", []int{4, 2, 4, 1, 2, 1}, []int{1, 1, 2, 2, 4, 4}},
		{"all identical", []int{7, 7, 7, 7}, []int{7, 7, 7, 7}},
		{"negative numbers", []int{-3, 10, -15, 0, 4, -1}, []int{-15, -3, -1, 0, 4, 10}},
	}

	for _, tc := range tests {
		got := slices.Clone(tc.input)
		mysort.Ints(got)
		if !slices.Equal(got, tc.want) {
			t.Errorf("Ints(%v) = %v, want %v", tc.input, got, tc.want)
		}
	}
}

func TestFloat64s(t *testing.T) {
	tests := []struct {
		name  string
		input []float64
		want  []float64
	}{
		{"nil slice", nil, nil},
		{"empty slice", []float64{}, []float64{}},
		{"single element", []float64{3.14}, []float64{3.14}},
		{"reverse sorted", []float64{5.5, 2.2, -1.1, -4.4}, []float64{-4.4, -1.1, 2.2, 5.5}},
		{"with duplicates", []float64{2.5, 1.0, 2.5, 0.5}, []float64{0.5, 1.0, 2.5, 2.5}},
		{"with infinities", []float64{1.0, math.Inf(1), -5.0, math.Inf(-1)}, []float64{math.Inf(-1), -5.0, 1.0, math.Inf(1)}},
	}

	for _, tc := range tests {
		got := slices.Clone(tc.input)
		mysort.Float64s(got)
		if !slices.Equal(got, tc.want) {
			t.Errorf("Float64s(%v) = %v, want %v", tc.input, got, tc.want)
		}
	}
}

func TestFloat64sWithNaN(t *testing.T) {
	input := []float64{3.5, math.NaN(), 1.2, math.NaN(), -2.0}
	mysort.Float64s(input)

	// First two elements must be NaN, followed by sorted numbers
	if !math.IsNaN(input[0]) || !math.IsNaN(input[1]) {
		t.Fatalf("expected NaN values at front, got %v", input)
	}
	wantRest := []float64{-2.0, 1.2, 3.5}
	if !slices.Equal(input[2:], wantRest) {
		t.Errorf("sorted portion = %v, want %v", input[2:], wantRest)
	}
}


func TestStrs(t *testing.T) {
	tests := []struct {
		name  string
		input []string
		want  []string
	}{
		{"nil slice", nil, nil},
		{"empty slice", []string{}, []string{}},
		{"single element", []string{"aaa"}, []string{"aaa"}},
		{"reverse sorted", []string{"aaaa","aaa","aa","a"}, []string{"a","aa","aaa","aaaa"}},
		{"with duplicates", []string{"a","aaa","aaa","aa"}, []string{"a","aa","aaa","aaa"}},
	}

	for _, tc := range tests {
		got := slices.Clone(tc.input)
		mysort.Strs(got)
		if !slices.Equal(got, tc.want) {
			t.Errorf("Strs(%v) = %v, want %v", tc.input, got, tc.want)
		}
	}
}
