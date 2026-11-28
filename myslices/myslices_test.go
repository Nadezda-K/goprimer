package myslices_test

import (
	"goprimer/myslices"
	"slices"
	"testing"
)

// ----------------------------------------------------------
// Test for func IntsEqual(s1, s2 []int) bool
// ----------------------------------------------------------
func TestIntsEqual(t *testing.T) {
	tests := []struct {
		name string
		s1   []int
		s2   []int
	}{
		{"Equal", []int{0, 48, 56, 100}, []int{0, 48, 56, 100}},
		{"Equal zeros", []int{0, 0, 0, 0}, []int{0, 0, 0, 0}},
		{"Nil", []int(nil), []int(nil)},
		{"Empty", []int{}, []int{}},
		{"Nil to Empty", []int(nil), []int{}},
		{"Different length", []int{0, 48, 56, 100}, []int{0, 48, 56}},
		{"Not equal", []int{0, 48, 56, 100}, []int{0, 48, 56, 8}},
		//{"", []int, []int},
		//{"", []int, []int},
	}

	for _, tc := range tests {
		got := myslices.IntsEqual(tc.s1, tc.s2)
		want := slices.Equal(tc.s1, tc.s2)
		if got != want {
			t.Errorf("%s: IntsEqual(%v, %v) = %v, want %v", tc.name, tc.s1, tc.s2, got, want)
		}
	}
}

//To test:
//Different lengths
//Empty and nil slices
//equal
//not equal

// ----------------------------------------------------------
// Test for func IntsClone(s []int) []int
// ----------------------------------------------------------
func TestIntsClone(t *testing.T) {
	var bigSlice []int
	for i := 0; i < 100000; i++ {
		bigSlice = append(bigSlice, i)
	}

	tests := []struct {
		name string
		s1   []int
	}{
		{"Normal", []int{0, 48, 56, 100}},
		{"One element", []int{100}},
		{"Zeros", []int{0, 0, 0, 0}},
		{"Nil", []int(nil)},
		{"Empty", []int{}},
		{"bigSlice", bigSlice},
	}

	for _, tc := range tests {
		got := myslices.IntsClone(tc.s1)
		want := slices.Clone(tc.s1)
		if !slices.Equal(got, want) {
			t.Errorf("%s: IntsClone(%v) = %v, want %v", tc.name, tc.s1, got, want)
		}
	}
}

// ----------------------------------------------------------
// Test for func IntsInsert(s []int, i int, v []int) ([]int, bool)
// ----------------------------------------------------------
func TestIntsInsert(t *testing.T) {
	tests := []struct {
		name  string
		slice []int
		i     int
		v     []int
	}{
		{"Insert middle", []int{1, 2, 5, 6}, 2, []int{3, 4}},
		{"Insert beginning", []int{3, 4}, 0, []int{1, 2}},
		{"Insert end", []int{1, 2}, 2, []int{3, 4}},
		{"Insert empty v", []int{1, 2, 3}, 1, []int{}},
		{"Insert into nil slice at 0", nil, 0, []int{1, 2}},
		{"Insert into empty slice at 0", []int{}, 0, []int{1, 2}},
	}

	for _, tc := range tests {
		got, gotBool := myslices.IntsInsert(tc.slice, tc.i, tc.v)
		wantBool := tc.i >= 0 && tc.i <= len(tc.slice)
		want := slices.Insert(tc.slice, tc.i, tc.v...)
		if !slices.Equal(got, want) || gotBool != wantBool {
			t.Errorf("%s: IntsInsert(%v) = %v, %v, want %v, %v",
				tc.name, tc.slice, got, gotBool, want, wantBool)
		}
	}
}

func TestIntsInsert_PanicsCases(t *testing.T) {
	tests := []struct {
		name     string
		slice    []int
		i        int
		v        []int
		want     []int
		wantBool bool
	}{
		{"Negative index", []int{1, 2, 3}, -1, []int{9}, nil, false},
		{"Index out of bounds", []int{1, 2, 3}, 4, []int{9}, nil, false},
	}

	for _, tc := range tests {
		got, gotBool := myslices.IntsInsert(tc.slice, tc.i, tc.v)
		if !slices.Equal(got, tc.want) || gotBool != tc.wantBool {
			t.Errorf("%s: IntsInsert(%v) = %v, %v, want %v, %v",
				tc.name, tc.slice, got, gotBool, tc.want, tc.wantBool)
		}
	}
}

// ----------------------------------------------------------
// Test for func IntsMax(s []int) (int, bool)
// ----------------------------------------------------------
func TestIntsMax(t *testing.T) {
	tests := []struct {
		name     string
		slice    []int
		want     int
		wantBool bool
	}{
		{"Positive numbers", []int{3, 10, 4, 7, 2}, 10, true},
		{"Negative numbers", []int{-10, -3, -50, -1}, -1, true},
		{"Max at first index", []int{99, 10, 20}, 99, true},
		{"Max at last index", []int{10, 20, 99}, 99, true},
		{"Single element", []int{42}, 42, true},
		{"All equal elements", []int{5, 5, 5}, 5, true},
		{"Nil slice", nil, 0, false},
		{"Empty slice", []int{}, 0, false},
		{"Zeroes slice", []int{0, 0, 0}, 0, true},
		{"Mixed numbers", []int{-3, -1, 2, 1, -10}, 2, true},
	}

	for _, tc := range tests {
		got, gotBool := myslices.IntsMax(tc.slice)
		if got != tc.want || gotBool != tc.wantBool {
			t.Errorf("%s: IntsMax(%v) = %v, %v, want %v, %v",
				tc.name, tc.slice, got, gotBool, tc.want, tc.wantBool)
		}
	}
}

// ----------------------------------------------------------
// Test for func IntsDeleteFunc(s []int, del func(int) bool) []int
// ----------------------------------------------------------
func TestIntsDeleteFunc(t *testing.T) {
	var bigSlice []int
	for i := 0; i < 100000; i++ {
		bigSlice = append(bigSlice, i)
	}

	isEven := func(n int) bool { return n%2 == 0 }
	isZero := func(n int) bool { return n == 0 }

	tests := []struct {
		name string
		s1   []int
		del  func(int) bool
	}{
		{"Normal", []int{0, 48, 56, 100}, isEven},
		{"Mixed", []int{1, 2, 3, 4, 5}, isEven},
		{"One element", []int{100}, isEven},
		{"Zeros", []int{0, 0, 0, 0}, isZero},
		{"Nil", []int(nil), isEven},
		{"Empty", []int{}, isEven},
		//{"bigSlice", bigSlice, isEven},
	}

	for _, tc := range tests {
		got := myslices.IntsDeleteFunc(tc.s1, tc.del)
		want := slices.DeleteFunc(tc.s1, tc.del)
		if !slices.Equal(got, want) {
			t.Errorf("%s: IntsDeleteFunc(%v) = %v, want %v", tc.name, tc.s1, got, want)
		}

		// Verify nil vs. non-nil empty slice preservation
		if (got == nil) != (want == nil) {
			t.Errorf("%s: nil mismatch: got nil=%v, want nil=%v", tc.name, got == nil, want == nil)
		}
	}
}

func TestIntsDeleteFunc_isModified(t *testing.T) {
	orig := []int{1, 2, 3, 4, 5}
	got := myslices.IntsDeleteFunc(orig, func(n int) bool { return n%2 == 0 })

	if &orig[0] != &got[0] {
		t.Errorf("got does not share backing array with orig: New slice was created. Want modifying old one.")
	}
}

// ----------------------------------------------------------
// Test for func IntsFilter(s []int, keep func(int) bool) []int
// ----------------------------------------------------------
func TestIntsFilter(t *testing.T) {
	isEven := func(n int) bool { return n%2 == 0 }
	isZero := func(n int) bool { return n == 0 }

	tests := []struct {
		name string
		s1   []int
		keep func(int) bool
		want []int
	}{
		{"Normal", []int{0, 48, 56, 100}, isEven, []int{0, 48, 56, 100}},
		{"Mixed", []int{1, 2, 3, 4, 5}, isEven, []int{2, 4}},
		{"No matches", []int{1, 3, 5}, isEven, []int{}},
		{"One element", []int{100}, isEven, []int{100}},
		{"Zeros", []int{0, 0, 0, 0}, isZero, []int{0, 0, 0, 0}},
		{"Nil", nil, isEven, nil},
		{"Empty", []int{}, isEven, []int{}},
	}

	for _, tc := range tests {
		got := myslices.IntsFilter(tc.s1, tc.keep)
		if !slices.Equal(got, tc.want) {
			t.Errorf("IntsFilter(%v) = %v, want %v", tc.s1, got, tc.want)
		}
		// Verify nil vs. non-nil empty slice preservation
		if (got == nil) != (tc.want == nil) {
			t.Errorf("nil mismatch: got nil=%v, want nil=%v", got == nil, tc.want == nil)
		}
	}
}

func TestIntsFilter_isModified(t *testing.T) {
	orig := []int{1, 2, 3, 4, 5}
	got := myslices.IntsFilter(orig, func(n int) bool { return n%2 == 0 })

	// if len(got) > 0 {
	// 	saved := orig[0]
	// 	got[0] = 999 // Mutate the returned slice
	// 	if orig[0] != saved {
	// 		t.Errorf("got shares backing array with orig: mutating got changed orig. Slice was modified, want new slice")
	// 	}
	// }
	//
	if &orig[0] == &got[0] {
		t.Errorf("got shares backing array with orig: mutating got changed orig. Slice was modified, want new slice")
	}
}

// ----------------------------------------------------------
// Test for func IntsMap(s []int, f func(int) int) []int
// ----------------------------------------------------------
func TestIntsMap(t *testing.T) {
	power2 := func(n int) int { return n * n }
	double := func(n int) int { return n * 2 }
	plus1 := func(n int) int { return n + 1 }

	tests := []struct {
		name string
		s1   []int
		mod  func(int) int
		want []int
	}{
		{"Positive numbers", []int{3, 10, 4, 7, 2}, double, []int{6, 20, 8, 14, 4}},
		{"Negative numbers", []int{-10, -3, -50, -1}, plus1, []int{-9, -2, -49, 0}},
		{"Mixed numbers", []int{-3, -1, 2, 1, -10}, power2, []int{9, 1, 4, 1, 100}},
		{"Zeroes slice", []int{0, 0, 0}, power2, []int{0, 0, 0}},
		{"Single element", []int{42}, plus1, []int{43}},
		{"Nil slice", nil, power2, []int{}},
		{"Empty slice", []int{}, power2, []int{}},
	}

	for _, tc := range tests {
		got := myslices.IntsMap(tc.s1, tc.mod)
		if !slices.Equal(got, tc.want) {
			t.Errorf("IntsMap(%v) = %v, want %v", tc.s1, got, tc.want)
		}
	}
}

func TestIntsMap_isModified(t *testing.T) {
	orig := []int{1, 2, 3, 4, 5}
	got := myslices.IntsMap(orig, func(n int) int { return n * 2 })

	if &orig[0] == &got[0] {
		t.Errorf("got shares backing array with orig: mutating got changed orig. Slice was modified, want new slice")
	}
}
