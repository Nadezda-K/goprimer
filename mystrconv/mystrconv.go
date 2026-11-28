package mystrconv

// ------------------------------------------------
//
//	FormatUint
//
// ------------------------------------------------
func FormatUint(u uint64, base int) (string, bool) {
	basetable := "0123456789abcdefghijklmnopqrstuvwxyz"

	if ok := (base >= 2 && base <= 36); !ok {
		return "", false
	}

	if u == 0 {
		return "0", true
	}

	var res string
	for u > 0 {
		x := u % uint64(base)
		res = string(basetable[x]) + res
		u = u / uint64(base)
	}
	return res, true
}

// ------------------------------------------------
//
//	FormatInt
//
// ------------------------------------------------
func FormatInt(i int64, base int) (string, bool) {
	isNegative := i < 0

	var u uint64
	if isNegative {
		u = uint64(-i) // same as u = 0 - uint64(i), but i = -i and u = uint64(i) overflows
	} else {
		u = uint64(i)
	}

	res, ok := FormatUint(u, base)
	if !ok {
		return "", false
	}

	if isNegative {
		res = "-" + res
	}

	return res, ok
}

// ------------------------------------------------
//
//	ParseUint
//
// ------------------------------------------------
func ParseUint(s string, base int, bitSize int) (uint64, bool) {
	basetable := "0123456789abcdefghijklmnopqrstuvwxyz"
	var ok bool
	var res uint64

	// check empty input
	ok = s != ""
	if !ok {
		return 0, false
	}

	// check bitSize
	ok = bitSize >= 0 && bitSize <= 64
	if !ok {
		return 0, false
	}
	if bitSize == 0 {
		bitSize = 64
	}

	// max value for different bitSize
	var maxValBitSize uint64
	switch bitSize {
	case 64:
		maxValBitSize = ^uint64(0)
	case 32:
		maxValBitSize = uint64(^uint32(0))
	case 16:
		maxValBitSize = uint64(^uint16(0))
	case 8:
		maxValBitSize = uint64(^uint8(0))
	default:
		// 1 << bitSize creates a 1 followed by 'bitSize' zeros.
		// Subtracting 1 turns all those trailing zeros into ones (the max value).
		maxValBitSize = (1 << bitSize) - 1
	}

	// check the base
	ok = base >= 2 && base <= 36
	if !ok {
		return 0, false
	}

	// Base validity
	// convert s to lower case
	s = toLowerCaseStr(s)
	//  check if values inside the input is in the given base range
	for _, v := range s {
		var digitValue int

		// convert rune to digit
		if v >= '0' && v <= '9' {
			digitValue = int(v - '0')
		} else if v >= 'a' && v <= 'z' {
			digitValue = int(v-'a') + 10
		} else {
			return 0, false
		}

		// The digit is within the base range
		if digitValue >= base {
			return 0, false
		}
	}

	for i := range s {
		for j := range basetable {
			if s[i] == basetable[j] {
				// check if uint64(j) is bigger than the maxValBitSize
				// e.g. ParseUint("7", 10, 2) str and base are correct but but 7 overflows bitSize of 2 (max 3 in decimal)
				if uint64(j) > maxValBitSize {
					return 0, false
				}
				// check for overflow of current bitSize
				if res > (maxValBitSize-uint64(j))/uint64(base) {
					return 0, false
				}
				res = res*uint64(base) + uint64(j)
				break
			}
		}
	}
	return res, true
}

// ------------------------------------------------
//
//	Atoi
//
// ------------------------------------------------

func Atoi(s string) (int, bool) {
	const maxUint64 = ^uint64(0) >> 1
	const minUint64Abs = maxUint64 + 1
	// const maxInt64 = int(^uint64(0) >> 1)
	// const minInt64 = ^int(^uint64(1) >> 1)

	var isNegative bool

	if len(s) > 1 && s[0] == '+' {
		isNegative = false
		s = s[1:]
	} else if len(s) > 1 && s[0] == '-' {
		isNegative = true
		s = s[1:]
	}

	nbrUint, ok := ParseUint(s, 10, 64)
	if !ok {
		return 0, ok
	}

	if isNegative {
		if nbrUint > minUint64Abs {
			return 0, false
		}
	} else if nbrUint > maxUint64 {
		if nbrUint > maxUint64 {
			return 0, false
		}
	}

	nbr := int(nbrUint)
	if isNegative {
		nbr = -nbr
	}
	return nbr, ok
}

// ------------------------------------------------
//
//	Helping function
//
// ------------------------------------------------
func toLowerCaseStr(s string) string {
	new_str := ""
	for _, v := range s {
		if v >= rune('A') && v <= rune('Z') {
			v = v - 'A' + 'a'
		}
		new_str += string(v)
	}
	return new_str
}
