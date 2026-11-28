package myutf8

import (
	"goprimer/mybits"
)

// --------------------------------------------------------
// ValidRune(r rune) bool
// --------------------------------------------------------
func ValidRune(r rune) bool {
	if r < 0 || r > 0x10ffff {
		return false
	}
	if r >= 0xd800 && r <= 0xdfff {
		return false
	}
	return true
}

// --------------------------------------------------------
// RuneLen(r rune) int
// --------------------------------------------------------
func RuneLen(r rune) int {
	isValid := ValidRune(r)

	if !isValid {
		return -1
	}

	lenInt := mybits.Len32(uint32(r))
	switch {
	case lenInt <= 7:
		return 1
	case lenInt <= 11:
		return 2
	case lenInt <= 16:
		return 3
	case lenInt <= 21:
		return 4
	default:
		return -1
	}
}

// --------------------------------------------------------
// EncodeRune(p []byte, r rune) (int, bool)
// --------------------------------------------------------
func EncodeRune(p []byte, r rune) (int, bool) {
	lenRune := RuneLen(r)

	if len(p) == 0 ||
		len(p) < lenRune {
		return 0, false
	}

	switch lenRune {
	case 1:
		p[0] = byte(r & 0x7f)
		return lenRune, true
	case 2:
		p[1] = byte((r & 0x3f) | 0x80)
		p[0] = byte(((r >> 6) & 0x1f) | 0xc0)
		return lenRune, true
	case 3:
		p[2] = byte((r & 0x3f) | 0x80)
		p[1] = byte(((r >> 6) & 0x3f) | 0x80)
		p[0] = byte(((r >> 12) & 0x0f) | 0xe0)
		return lenRune, true
	case 4:
		p[3] = byte((r & 0x3f) | 0x80)
		p[2] = byte(((r >> 6) & 0x3f) | 0x80)
		p[1] = byte(((r >> 12) & 0x3f) | 0x80)
		p[0] = byte(((r >> 18) & 0x07) | 0xf0)
		return lenRune, true
	case -1:
		r = 0xfffd
		p[2] = byte((r & 0x3f) | 0x80)
		p[1] = byte(((r >> 6) & 0x3f) | 0x80)
		p[0] = byte(((r >> 12) & 0x0f) | 0xe0)
		return 3, true
	default:
		return 0, false
	}
}

// --------------------------------------------------------
// AppendRune(p []byte, r rune) []byte
// --------------------------------------------------------
func AppendRune(p []byte, r rune) []byte {
	myBuffer := make([]byte, 4)
	sizeBuf, _ := EncodeRune(myBuffer, r)

	p = append(p, myBuffer[:sizeBuf]...)

	return p
}
