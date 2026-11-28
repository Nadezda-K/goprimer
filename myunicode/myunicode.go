package myunicode

// --------------------------------------------------------
// IsDigit(r rune) bool
// --------------------------------------------------------
func IsDigit(r rune) bool {
	if r >= '0' && r <= '9' {
		return true
	}
	return false
}

// --------------------------------------------------------
// IsLetter(r rune) bool
// --------------------------------------------------------
func IsLetter(r rune) bool {
	if (r >= 'a' && r <= 'z') ||
		(r >= 'A' && r <= 'Z') {
		return true
	}
	return false
}

// --------------------------------------------------------
// IsSpace(r rune) bool
// --------------------------------------------------------
func IsSpace(r rune) bool {
	if r == ' ' ||
		r == 9 ||
		r == 10 ||
		r == 11 ||
		r == 12 ||
		r == 13 {
		return true
	}
	return false
}

// --------------------------------------------------------
//
//	IsUpper(r rune) bool
//
// --------------------------------------------------------
func IsUpper(r rune) bool {
	if r >= 'A' && r <= 'Z' {
		return true
	}
	return false
}

// --------------------------------------------------------
//
//	IsLower(r rune) bool
//
// --------------------------------------------------------
func IsLower(r rune) bool {
	if r >= 'a' && r <= 'z' {
		return true
	}
	return false
}

// --------------------------------------------------------
// IsPunct(r rune) bool
// --------------------------------------------------------
func IsPunct(r rune) bool {
	var isNotPunct bool
	if (r >= '0' && r <= '9') ||
		(r >= 0 && r <= 31) || r == 127 || // non-printable characters
		(r == ' ') ||
		(r >= 'a' && r <= 'z') ||
		(r >= 'A' && r <= 'Z') {
		isNotPunct = true
	}
	if !isNotPunct &&
		(r >= 0 && r < 0x0080) { // 0x0080 = rune(128), euro sign
		return true
	}
	return false
}

// --------------------------------------------------------
// IsControl(r rune) bool
// --------------------------------------------------------
func IsControl(r rune) bool {
	if (r >= 0 && r <= 31) || r == 127 {
		return true
	}
	return false
}

// --------------------------------------------------------
// ToUpper(r rune) rune
// --------------------------------------------------------
func ToUpper(r rune) rune {
	isLower := IsLower(r)
	if isLower {
		return r - 'a' + 'A'
	}
	return r
}

// --------------------------------------------------------
// ToLower(r rune) rune
// --------------------------------------------------------
func ToLower(r rune) rune {
	isUpper := IsUpper(r)
	if isUpper {
		return r - 'A' + 'a'
	}
	return r
}
