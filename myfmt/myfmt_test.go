package myfmt_test

import (
	"errors"
	"goprimer/myfmt"
	"goprimer/mylist"
	"math"
	"testing"
)

func TestSprint(t *testing.T) {
	//var x *int // Declare a pointer to an int
	//x = nil    // Assign a nil value to the pointer

	tests := []struct {
		name  string
		input any
		want  string
	}{
		{"42", 42, "42"},
		{"int64", int64(-7), "-7"},
		{"uint64", uint64(0), "0"},
		{"uint64", uint64(10), "10"},
		{"string", "hi", "hi"},
		{"empty string", "", ""},
		{"true", true, "true"},
		{"flase", false, "false"},
		{"nil", nil, "<nil>"},
		{"error", errors.New("boom"), "boom"},
		{"[]byte", []byte("abc"), "abc"},
		{"float", 3.5, "%!(unsupported type)"},
		{"int slice", []int{1}, "%!(unsupported type)"},
		//{"nil pointer", x, fmt.Sprint(x)},
		{"empty []byte", []byte{}, ""},
		{"nil []byte", []byte(nil), ""},
		{"typed nil pointer", (*int)(nil), "%!(unsupported type)"},
		{"custom error", myErr("My Error !!!"), "My Error !!!"},
		{"max uint64", uint64(math.MaxUint64), "18446744073709551615"},
		{"min int64", int64(math.MinInt64), "-9223372036854775808"},
	}

	for _, tc := range tests {
		got := myfmt.Sprint(tc.input)
		if got != tc.want {
			t.Errorf("%s: mySprint(%v) = %s, want %s", tc.name, tc.input, got, tc.want)
		}
	}
}

type myErr string

func (e myErr) Error() string {
	return string(e)
}

func TestSprintWithList(t *testing.T) {
	var v myErr = "My Error !!!"

	caseList := mylist.New()
	caseList = caseList.Init()

	start := caseList.PushBack(int(42))
	caseList.PushBack("My brain is dead!")
	caseList.PushBack(false)
	caseList.PushBack(v)

	expected := []string{"42", "My brain is dead!", "false", "My Error !!!"}

	i := 0
	for i != caseList.Len() {
		got := myfmt.Sprint(start.Value)
		if got != expected[i] {
			t.Errorf("%v: mySprint(%v) = %s, want %s",
				start.Value, start.Value, got, expected[i])
		}
		start = start.Next()
		i++
	}
}
