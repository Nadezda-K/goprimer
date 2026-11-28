package myhex

// ------------------------------------------------
//
//	Encode
//
// ------------------------------------------------
func Encode(src []byte) []byte {
	const hextable = "0123456789abcdef"

	res := make([]byte, len(src)*2)
	for i, v := range src {
		res[2*i] = hextable[v>>4]
		res[2*i+1] = hextable[v&0x0f]
	}

	return res
}

// ------------------------------------------------
//
//	Decode
//
// ------------------------------------------------
func Decode(src []byte) ([]byte, bool) {
	const hextable = "0123456789abcdef"
	// check odd length of base
	if len(src)%2 == 1 {
		return nil, false
	}

	// check a byte outside 0-9, a-f, A-F
	for _, v := range src {
		isValid := (v >= '0' && v <= '9') ||
			(v >= 'a' && v <= 'f') ||
			(v >= 'A' && v <= 'F')

		if !isValid {
			return nil, false
		}
	}

	var res []byte
	for i := 0; i < len(src); i += 2 {
		check_val1 := -1
		check_val2 := -1
		for j := range hextable {
			if hextable[j] == toLowerCaseByte(src[i]) {
				check_val1 = j
			}
			if hextable[j] == toLowerCaseByte(src[i+1]) {
				check_val2 = j
			}
		}
		if (check_val1 == -1) || (check_val2 == -1) {
			return nil, false
		}
		// Combine the two 4-bit nibbles into one 8-bit byte
		res = append(res, byte((check_val1<<4)|check_val2))
	}

	return res, true
}

// ------------------------------------------------
//
//	Helping function
//
// ------------------------------------------------
func toLowerCaseByte(x byte) byte {
	if rune(x) >= 'A' && rune(x) <= 'Z' {
		return byte(rune(x) + 'a' - 'A')
	}
	return x
}
