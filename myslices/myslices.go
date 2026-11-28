package myslices

// ----------------------------------------------------------
// func IntsEqual(s1, s2 []int) bool
// ----------------------------------------------------------
func IntsEqual(s1, s2 []int) bool {
	if len(s1) != len(s2) {
		return false
	}

	for i, _ := range s1 {
		if s1[i] != s2[i] {
			return false
		}
	}

	return true
}

//To test:
//Different lengths
//Empty and nil slices
//equal
//not equal

// ----------------------------------------------------------
// func IntsClone(s []int) []int
// ----------------------------------------------------------
func IntsClone(s []int) []int {
	if s == nil {
		return nil
	}

	//clone := s
	//return clone
	// fails:
	// Slices are headers (pointer, length, capacity). Simple assignment only
	// copies the header, so both slices still share the same underlying array.
	// Modifying clone[0] would also overwrite s[0].

	return append([]int{}, s...) // in originl function
	// works:
	// Appending to an empty slice literal allocates a new underlying array
	// and copies all elements over, making the clone independent of s.

}

// ----------------------------------------------------------
// func IntsInsert(s []int, i int, v []int) ([]int, bool)
// ----------------------------------------------------------
func IntsInsert(s []int, i int, v []int) ([]int, bool) {
	if i < 0 || i > len(s) {
		return nil, false
	}
	res := append(s[:i], v...)
	res = append(res, s[i:]...)
	return res, true
}

// ----------------------------------------------------------
// func IntsMax(s []int) (int, bool)
// ----------------------------------------------------------
func IntsMax(s []int) (int, bool) {
	if s == nil || len(s) == 0 {
		return 0, false
	}

	maxVal := s[0]
	for _, v := range s {
		if maxVal < v {
			maxVal = v
		}
	}

	return maxVal, true
}

// ----------------------------------------------------------
// func IntsDeleteFunc(s []int, del func(int) bool) []int
// ----------------------------------------------------------
func IntsDeleteFunc(s []int, del func(int) bool) []int {
	if s == nil {
		return nil
	}
	// Creating new array
	// res := make([]int, 0)
	// for _, v := range s {
	// 	if !del(v) { // '!' because we want to delete when true and keep when false
	// 		res = append(res, v)
	// 	}
	// }
	// return res

	// Modyfying existing
	countNew := 0
	for i := 0; i < len(s); i++ {
		value := s[i]
		if !del(value) {
			s[countNew] = value
			countNew++
		}
	}

	clear(s[countNew:])
	return s[:countNew]
}

// ----------------------------------------------------------
// func IntsFilter(s []int, keep func(int) bool) []int
// ----------------------------------------------------------
func IntsFilter(s []int, keep func(int) bool) []int {
	if s == nil {
		return nil
	}

	res := make([]int, 0, len(s))

	for _, v := range s {
		if keep(v) {
			res = append(res, v)
		}
	}
	return res
}

// ----------------------------------------------------------
// func IntsMap(s []int, f func(int) int) []int
// ----------------------------------------------------------
func IntsMap(s []int, f func(int) int) []int {
	if s == nil {
		return []int{}
	}
	if len(s) == 0 {
		return []int{}
	}
	if f == nil {
		panic("myslices.IntsMap: nil function")
	}

	res := make([]int, 0, len(s))
	for _, v := range s {
		res = append(res, f(v))
	}

	return res
}
