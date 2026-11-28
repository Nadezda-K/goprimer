package mystrings_test

import (
	"goprimer/mystrings"
	"strings"
	"testing"
)

// --------------------------------------------------------
// func Index(s, substr string) int  {
// --------------------------------------------------------
func TestIndex(t *testing.T) {
	tests := []struct {
		name   string
		str    string
		substr string
	}{
		{"In the beginnig", "golang", "go"},
		{"In the end", "banana", "an"},
		{"In epmty substr", "hello", ""},
		{"Both empty", "", ""},
		{"Longer substr", "short", "longerstring"},
		{"Emojies", "🐹🧪💻", "🧪"},
		{"Emojies 2", "🐹🧪💻✅🚀❌🔍⏱️⚡", "💻"},
		{"Emojies 3", "🐹🧪💻✅🚀❌🔍⏱️⚡", "🐹"},
		{"Emojies 4", "🐹🧪💻✅🚀❌🔍⏱️⚡", "⚡"},
	}
	for _, tc := range tests {
		got := mystrings.Index(tc.str, tc.substr)
		want := strings.Index(tc.str, tc.substr)
		if got != want {
			t.Errorf("%s: Index(%s, %s) = %v; want %v", tc.name, tc.str, tc.substr, got, want)
		}
	}
}

// --------------------------------------------------------
// func Index(s, substr string) int  {
// --------------------------------------------------------
func TestHasPrefix(t *testing.T) {
	tests := []struct {
		name   string
		str    string
		substr string
	}{
		{"In the beginnig", "golang", "go"},
		{"In the end", "banana", "an"},
		{"In epmty substr", "hello", ""},
		{"Both empty", "", ""},
		{"Longer substr", "short", "longerstring"},
		{"Emojies", "🐹🧪💻", "🧪"},
		{"Emojies 2", "🐹🧪💻✅🚀❌🔍⏱️⚡", "💻"},
		{"Emojies 3", "🐹🧪💻✅🚀❌🔍⏱️⚡", "🐹"},
		{"Emojies 4", "🐹🧪💻✅🚀❌🔍⏱️⚡", "⚡"},
	}
	for _, tc := range tests {
		got := mystrings.HasPrefix(tc.str, tc.substr)
		want := strings.HasPrefix(tc.str, tc.substr)
		if got != want {
			t.Errorf("%s: HasPrefix(%s, %s) = %v; want %v", tc.name, tc.str, tc.substr, got, want)
		}
	}
}

// --------------------------------------------------------
// func Cut(s, sep string) (before, after string, found bool) {
// --------------------------------------------------------
func TestCut(t *testing.T) {
	tests := []struct {
		name   string
		str    string
		substr string
	}{
		{"In the beginnig 1", "golang", "go"},
		{"In the beginnig Several", "golangolangolango", "go"},
		{"Spaces", "golang golang golang go", " "},
		{"Spaces", "            ", " "},
		{"Spaces 2", "            ", "    "},
		{"In the end 1", "banana", "ana"},
		{"In epmty str", "", "hello"},
		{"In epmty substr", "hello", ""},
		{"Both empty", "", ""},
		{"Substring not in string", "five", "c"},
		{"Longer substr", "string", "longerstring"},
		{"Emojies", "🐹🧪💻", "🧪"},
		{"Emojies 2", "🐹🧪💻🐹✅🚀❌🐹🔍⏱️🐹⚡", "🐹"},
		{"Emojies 3", "🧪💻🐹✅🚀❌🐹🔍⏱️🐹⚡", "🐹"},
		{"Emojies 3", "🧪💻🐹✅🚀❌🐹🔍⏱️🐹", "🐹"},
		{"Emojies 4", "🧪💻🐹🐹✅🚀❌🐹🐹🔍⏱️🐹🐹🐹", "🐹"},
		{"Invalid string", "a\xffb", "r"},
		{"Invalid string", "\xe6\x97", "r"},
		{"Error rune", "a\xffb", "�"},
		{"Error rune", "\xe6\x97", "�"},
	}
	for _, tc := range tests {
		gotB, gotA, gotF := mystrings.Cut(tc.str, tc.substr)
		wantB, wantA, wantF := strings.Cut(tc.str, tc.substr)
		if gotB != wantB || gotA != wantA || gotF != wantF {
			t.Errorf("%s: Cut(%s, %s) = %v; want %v", tc.name, tc.str, tc.substr, gotB, wantB)
		}
	}
}

// --------------------------------------------------------
// func Count(s, substr string) int {
// --------------------------------------------------------
func TestCount(t *testing.T) {
	tests := []struct {
		name   string
		str    string
		substr string
	}{
		{"In the beginnig 1", "golang", "go"},
		{"In the beginnig Several", "golangolangolango", "go"},
		{"Spaces", "golang golang golang go", " "},
		{"Spaces", "            ", " "},
		{"Spaces 2", "            ", "    "},
		{"In the end 1", "banana", "ana"},
		{"In epmty str", "", "hello"},
		{"In epmty substr", "hello", ""},
		{"Both empty", "", ""},
		{"Substring not in string", "five", "c"},
		{"Longer substr", "string", "longerstring"},
		{"Emojies", "🐹🧪💻", "🧪"},
		{"Emojies 2", "🐹🧪💻🐹✅🚀❌🐹🔍⏱️🐹⚡", "🐹"},
		{"Emojies 3", "🧪💻🐹✅🚀❌🐹🔍⏱️🐹⚡", "🐹"},
		{"Emojies 3", "🧪💻🐹✅🚀❌🐹🔍⏱️🐹", "🐹"},
		{"Emojies 4", "🧪💻🐹🐹✅🚀❌🐹🐹🔍⏱️🐹🐹🐹", "🐹"},
		{"Invalid string", "a\xffb", "r"},
		{"Invalid string", "\xe6\x97", "r"},
		{"Error rune", "a\xffb", "�"},
		{"Error rune", "\xe6\x97", "�"},
	}
	for _, tc := range tests {
		got := mystrings.Count(tc.str, tc.substr)
		want := strings.Count(tc.str, tc.substr)
		if got != want {
			t.Errorf("%s: Count(%s, %s) = %v; want %v", tc.name, tc.str, tc.substr, got, want)
		}
	}
}

// --------------------------------------------------------
// func IndexRune(s string, r rune) int {
// --------------------------------------------------------
func TestIndexRune(t *testing.T) {
	tests := []struct {
		name   string
		str    string
		substr rune
	}{
		{"In the beginnig 1", "golang", 'g'},
		{"In the beginnig Several", "golangolangolango", 'g'},
		{"Spaces", "golang golang golang go", ' '},
		{"Spaces", "            ", ' '},
		{"Spaces 2", "            ", '	'},
		{"In the end 1", "banana", 'a'},
		{"In epmty str", "", 'h'},
		{"Substring not in string", "five", 'c'},
		{"Emojies", "🐹🧪💻", '🧪'},
		{"Emojies 2", "🐹🧪💻🐹✅🚀❌🐹🔍⏱️🐹⚡", '🐹'},
		{"Emojies 3", "🧪💻🐹✅🚀❌🐹🔍⏱️🐹⚡", '🐹'},
		{"Invalid string", "a\xffb", 'r'},
		{"Invalid string", "\xe6\x97", 'r'},
		{"Error rune", "a\xffb", '�'},
		{"Error rune", "\xe6\x97", '�'},
		{"Invalid rune", "golangolangolango", rune(0x110000)},
		{"Invalid rune", "\xe6\x97", rune(0x110000)},
	}
	for _, tc := range tests {
		got := mystrings.IndexRune(tc.str, tc.substr)
		want := strings.IndexRune(tc.str, tc.substr)
		if got != want {
			t.Errorf("%s: IndexRune(%s, %c) = %v; want %v", tc.name, tc.str, tc.substr, got, want)
		}
	}

}

// --------------------------------------------------------
// func TrimSpace(s string) string
// --------------------------------------------------------
func TestTrimSpace(t *testing.T) {
	tests := []struct {
		name string
		str  string
		want string
	}{
		{"No spaces", "hello", "hello"},
		{"Both sides", "  hi  there \n", "hi  there"},
		{"Leading spaces", "   hello", "hello"},
		{"Trailing spaces", "hi  th\nere 	", "hi  th\nere"},
		{"Spaces inside", "hello world", "hello world"},
		{"Empty string", "", ""},
		{"All spaces", "   ", ""},
		{"UTF-8 boundaries safely untouched", " 👋 hello ", "👋 hello"},
		{"Test 5", "     🧪 💻 🐹🐹 ✅🚀 ❌🐹🐹🔍 ⏱️ 🐹🐹  🐹    ", "🧪 💻 🐹🐹 ✅🚀 ❌🐹🐹🔍 ⏱️ 🐹🐹  🐹"},
		{"Test 6", "\u00A0hi\u00A0", "\u00A0hi\u00A0"},
	}
	for _, tc := range tests {
		got := mystrings.TrimSpace(tc.str)
		want := tc.want
		if got != want {
			t.Errorf("%s: TrimSpace(%s) = %s; want %s", tc.name, tc.str, got, tc.want)
		}
	}

}

// --------------------------------------------------------
// func ToLower(s string) string
// --------------------------------------------------------
func TestToLower(t *testing.T) {
	tests := []struct {
		name string
		str  string
		want string
	}{
		{"Test 1", "Gopher", "gopher"},
		{"Test 2", "HÉLLO", "hÉllo"},
		{"Empty string", "", ""},
		{"All lowercase", "hello", "hello"},
		{"All uppercase", "HELLO", "hello"},
		{"Mixed case", "GoLang 2026", "golang 2026"},
		{"Test 4", "\u00A0HI\u00A0", "\u00A0hi\u00A0"},
		{"Test 5", "🧪💻🐹🐹✅🚀❌🐹🐹🔍⏱️🐹🐹🐹", "🧪💻🐹🐹✅🚀❌🐹🐹🔍⏱️🐹🐹🐹"},
		{"Special symbols", "!@#123", "!@#123"},
	}
	for _, tc := range tests {
		got := mystrings.ToLower(tc.str)
		want := tc.want
		if got != want {
			t.Errorf("%s: ToLower(%s) = %s; want %s", tc.name, tc.str, got, tc.want)
		}
	}
}

// --------------------------------------------------------
// func Repeat(s string, count int) (string, bool)
// --------------------------------------------------------
func TestRepeat(t *testing.T) {
	maxInt := int(^uint64(0) >> 1)

	tests := []struct {
		name  string
		str   string
		count int
		want  string
		wantB bool
	}{
		{"Negative count", "abc", -1, "", false},
		{"Zero count", "abc", 0, "", true},
		{"Empty string, positive count", "", 5, "", true},
		{"Count equals 1", "abc", 1, "abc", true},
		{"Standard repeat", "a", 3, "aaa", true},
		{"Multi-character repeat", "go", 2, "gogo", true},
		{"Overflow protection triggered", "abc", maxInt, "", false},
	}
	for _, tc := range tests {
		got, gotBool := mystrings.Repeat(tc.str, tc.count)
		if got != tc.want || gotBool != tc.wantB {
			t.Errorf("%s: Repeat(%s,%d) = %s; want %s", tc.name, tc.str, tc.count, got, tc.want)
		}
	}

}
