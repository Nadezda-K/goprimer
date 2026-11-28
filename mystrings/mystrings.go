package mystrings

import (
	"goprimer/myunicode"
)

// --------------------------------------------------------
// Index(s, substr string) int
// --------------------------------------------------------
func Index(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		check := s[i:(i + len(substr))]
		if check == substr {
			return i
		}
	}
	return -1
}
func HasPrefix(s, prefix string) bool {
	pos := Index(s, prefix)
	if pos == 0 {
		return true
	}
	return false
}

// --------------------------------------------------------
// Cut(s, sep string) (before, after string, found bool)
// --------------------------------------------------------
func Cut(s, sep string) (before, after string, found bool) {
	before = s
	after = ""
	found = false
	pos := Index(s, sep)
	if pos == -1 {
		return before, after, found
	}
	before = s[0:pos]
	after = s[pos+len(sep):]
	found = true
	return before, after, found
}

// --------------------------------------------------------
// Count(s, substr string) int
// --------------------------------------------------------
func Count(s, substr string) int {
	if substr == "" {
		return len([]rune(s)) + 1
	}

	count := 0
	for i := 0; i <= len(s)-len(substr); i++ {
		check := s[i:(i + len(substr))]
		if check == substr {
			count++
			i = i + len(substr) - 1
		}
	}

	return count
}

// --------------------------------------------------------
//
//	IndexRune(s string, r rune) int
//
// --------------------------------------------------------
func IndexRune(s string, r rune) int {
	for i, v := range s {
		if v == r {
			return i
		}
	}
	return -1
}

// --------------------------------------------------------
// func TrimSpace(s string) string
// --------------------------------------------------------
func TrimSpace(s string) string {
	if len(s) == 0 {
		return s
	}
	var isSpace bool
	firstRune := 0
	for i, v := range s {
		//fmt.Printf("at: %d\n", i)
		isSpace = myunicode.IsSpace(v)
		if isSpace && i == firstRune {
			firstRune++
		} else if !isSpace {
			break
		}
	}
	s = s[firstRune:]

	if len(s) != 0 {
		// based on our yunicode.IsSpace() function that count as spaces ontly ASCII spaces
		// can use ONLY because single-byte ASCII characters (including standard spaces) always
		// start with a 0 bit (0xxxxxxx). Multi-byte continuation bytes (2nd, 3rd, and 4th bytes)
		// always start with 10 bits (10xxxxxx).
		for i := len(s) - 1; i >= 0; i-- {
			//fmt.Printf("at: %d\n", i)
			isSpace = myunicode.IsSpace(rune(s[len(s)-1]))
			if isSpace && i == len(s)-1 {
				s = s[:len(s)-1]
				//i = len(s) - 1
			} else if !isSpace {
				break
			}

		}
	} else {
		return s
	}

	return s
}

// --------------------------------------------------------
// func ToLower(s string) string
// --------------------------------------------------------
func ToLower(s string) string {
	if len(s) == 0 {
		return s
	}

	var res string
	for _, v := range s {
		res += string(myunicode.ToLower(v))
	}

	return res
}

// --------------------------------------------------------
// func Repeat(s string, count int) (string, bool)
// --------------------------------------------------------
func Repeat(s string, count int) (string, bool) {
	switch {
	case count < 0:
		return "", false
	case count == 0 || len(s) == 0:
		return "", true
	case count == 1:
		return s, true
	default:
		// check for overflow (len(s)*count)
		maxInt := int(^uint64(0) >> 1)
		if len(s) > maxInt/count {
			return "", false
		} else {
			res := string("")
			for i := 0; i < count; i++ {
				res += s
			}
			return res, true
			// 		// Allocate exact size once using built-in make (no "strings" import)
			// buf := make([]byte, len(s)*count)
			// bp := copy(buf, s)
			// for bp < len(buf) {
			// 	copy(buf[bp:], buf[:bp])
			// 	bp *= 2
			// }
			// return string(buf), true
			// • Doubling with copy avoids O(n²) slowdowns.
			// Instead of res += s copying the entire string on every iteration,
			// copy(buf[bp:], buf[:bp]) doubles the copied bytes each step, finishing
			// in \(\log_2(\text{count})\) steps with a single allocation.
			// (If your assignment also forbids make or copy, you can keep your
			//  original res += s loop below the maxInt check, as long as len(s) == 0 is
			// handled above it.)

		}

	}

}
