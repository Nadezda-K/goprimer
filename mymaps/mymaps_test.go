package mymaps_test

import (
	"goprimer/mymaps"
	"maps"
	"testing"
)

// --------------------------------------------------
// func Equal(m1, m2 map[string]int) bool
// --------------------------------------------------

func TestEqual(t *testing.T) {
	tests := []struct {
		name string
		m1   map[string]int
		m2   map[string]int
	}{
		{"both nil", nil, nil},
		{"nil and empty map", nil, map[string]int{}},
		{"empty and nil map", map[string]int{}, nil},
		{"both empty maps", map[string]int{}, map[string]int{}},
		{"identical maps", map[string]int{"a": 1, "b": 2}, map[string]int{"b": 2, "a": 1}},
		{"different lengths", map[string]int{"a": 1}, map[string]int{"a": 1, "b": 2}},
		{"same length different keys", map[string]int{"a": 1}, map[string]int{"b": 1}},
		{"same keys different values", map[string]int{"a": 1}, map[string]int{"a": 2}},
		{"zero value vs missing key", map[string]int{"a": 0}, map[string]int{"b": 1}},
	}

	for _, tc := range tests {
		got := mymaps.Equal(tc.m1, tc.m2)
		want := maps.Equal(tc.m1, tc.m2)
		if got != want {
			t.Errorf("Equal(%v, %v) = %v; want %v", tc.m1, tc.m2, got, want)
		}
	}
}

// --------------------------------------------------
// func Clone(m map[string]int) map[string]int
// --------------------------------------------------
func TestClone(t *testing.T) {
	tests := []struct {
		name string
		m    map[string]int
	}{
		{"Normal", map[string]int{"a": 0, "b": 48, "c": 56, "d": 100}},
		{"One element", map[string]int{"a": 100}},
		{"Zeros", map[string]int{"a": 0, "b": 0, "c": 0, "d": 0}},
		{"Nil", map[string]int(nil)},
		//A nil map behaves like an empty map when reading, but attempts to write to a nil map will cause a runtime panic; don’t do that.
		//var m map[string]int = is nil; it doesn’t point to an initialized map. To initialize a map, use the built in make function: m = make(map[string]int)
		{"Empty", map[string]int{}},
	}

	for _, tc := range tests {
		got := mymaps.Clone(tc.m)
		want := maps.Clone(tc.m)
		if !maps.Equal(got, want) {
			t.Errorf("%s: IntsClone(%v) = %v, want %v", tc.name, tc.m, got, want)
		}

		// Mutation test for check if the copy is shallow
		// shallow copy - sharing underlying memory => mutation of one will change another as well
		// deep copy  -  does not share underlying memory
		if got != nil {
			got["z"] = 40
			i, ok := tc.m["z"]
			if i != 40 && !ok {
				t.Errorf("Not shallow copy. Elements do not share address")
			}
		}
	}
}

// --------------------------------------------------
// func Clear(m map[string]int)
// --------------------------------------------------
func TestClear(t *testing.T) {
	tests := []struct {
		name    string
		m       map[string]int
		wantLen int
	}{
		{"Normal", map[string]int{"a": 0, "b": 48, "c": 56, "d": 100}, 0},
		{"One element", map[string]int{"a": 100}, 0},
		{"Zeros", map[string]int{"a": 0, "b": 0, "c": 0, "d": 0}, 0},
		//{"Nil", map[string]int(nil), nil},
		{"Empty", map[string]int{}, 0},
	}

	for _, tc := range tests {
		mymaps.Clear(tc.m)
		if tc.m != nil {
			if len(tc.m) != 0 {
				t.Errorf("Not cleared")
			}
		}

	}
}
