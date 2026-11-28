package mymaps

// --------------------------------------------------
// func Equal(m1, m2 map[string]int) bool
// --------------------------------------------------
func Equal(m1, m2 map[string]int) bool {
	if m1 == nil && m2 == nil {
		return true
	}

	if len(m1) != len(m2) {
		return false
	}

	//isInMap1 := false
	for key1, value1 := range m1 {
		i, ok := m2[key1]
		if i != value1 || !ok {
			return false
		}
	}

	return true

}

// --------------------------------------------------
// func Clone(m map[string]int) map[string]int
// --------------------------------------------------
func Clone(m map[string]int) map[string]int {
	if m == nil {
		return nil
	}

	clone := m
	return clone
}

// --------------------------------------------------
// func Clear(m map[string]int)
// --------------------------------------------------
func Clear(m map[string]int) {
	if m == nil {
		return
	}

	for key, _ := range m {
		delete(m, key)
	}
}
