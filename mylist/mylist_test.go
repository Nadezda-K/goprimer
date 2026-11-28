package mylist_test

import (
	"goprimer/mylist"
	"testing"

	//"container/list"
	"fmt"
)

// --------------------------------------------------
//
// --------------------------------------------------

func TestMyList(t *testing.T) {
	var isCorrect bool

	var zl mylist.List
	if zl.Front() != nil || zl.Back() != nil || zl.Len() != 0 {
		t.Errorf("Zero value error\n")
	}
	e := zl.PushBack(42) // to check it is usable
	if zl.Len() != 1 || zl.Front() != e || zl.Back() != e {
		t.Errorf("zero value list is not usable after PushBack")
	}

	n := mylist.New()
	n = n.Init()
	nMark := n.PushBack(100)

	l := mylist.New()
	if l.Front() != nil || l.Back() != nil || l.Len() != 0 {
		t.Errorf("New() method error\n")
	}

	l.Init()
	if l.Front() != nil || l.Back() != nil || l.Len() != 0 {
		t.Errorf("Init() method error\n")
	}

	if l.Front() != nil {
		t.Errorf("Front() error (empty list): got %v, want nil\n", l.Front())
	}
	// InsretAfter empty list
	if l.InsertAfter(200, l.Front()) != nil {
		t.Errorf("InsertAfter() empty list\n")
	}
	// Remove empty list
	if l.Remove(l.Front()) != nil {
		t.Errorf("Remove() empty list\n")
	}

	//------------------------------------------------
	// PushBack tests
	//------------------------------------------------
	length := 0
	check := []int{}
	for i := 0; i < 10; i++ {
		l.PushBack(i)
		check = append(check, i)
		length++
	}
	//myPrint(l, check)

	isCorrect = myCheck(l, check)
	if !isCorrect {
		t.Errorf("PushBack() error")
	}

	if l.Len() != length {
		t.Errorf("Len() error\n")
	}

	if l.Front().Value != check[0] {
		t.Errorf("Front() error (not empty list): got %v, want %v\n", l.Front().Value, check[0])
	}

	//------------------------------------------------
	// InsertAfter tests
	//------------------------------------------------
	// insert in the middle
	i := 0
	for e := l.Front(); e != nil; e = e.Next() {
		if i == 3 {
			l.InsertAfter(99, e)
			check = append(check[:i+1], append([]int{99}, check[i+1:]...)...)
			break
		}
		i++
	}
	//myPrint(l, check)
	isCorrect = myCheck(l, check)
	if !isCorrect {
		t.Errorf("InsertAfter() in the middle error")
	}

	// inserting after the tail
	newTail := l.InsertAfter(999, l.Back())
	check = append(check, 999)
	if newTail == nil || l.Back() != newTail || l.Back().Value != 999 {
		t.Errorf("InsertAfter() tail did not update link")
	}
	isCorrect = myCheck(l, check)
	if !isCorrect {
		t.Errorf("InsertAfter() tail error")
	}

	// wrong list
	if l.InsertAfter(200, nMark) != nil {
		t.Errorf("InsertAfter() wrong list error\n")
	}
	// InsretAfter nil mark
	if l.InsertAfter(200, nil) != nil {
		t.Errorf("InsertAfter() nil mark error\n")
	}

	//------------------------------------------------
	// Remove tests
	//------------------------------------------------
	// wrong list
	if l.Remove(nMark) != nil {
		t.Errorf("Remove() wrong list error\n")
	}
	// Remove nil mark
	if l.Remove(nil) != nil {
		t.Errorf("Remove() nil element error\n")
	}

	removeList := []int{len(check) - 1, 0, 5}
	for _, r := range removeList {
		i := 0
		for e := l.Front(); e != nil; e = e.Next() {
			if i == r {
				wantVal := check[i]
				gotVal := l.Remove(e)
				if gotVal != wantVal {
					t.Errorf("Remove() returned %v, want %v\n", gotVal, wantVal)
				}
				// Double-remove on detached element should return nil & not change Len
				if l.Remove(e) != nil {
					t.Errorf("double Remove() should return nil\n")
				}
				check = append(check[:i], check[i+1:]...)
				break
			}
			i++
		}
		//myPrint(l, check)
		isCorrect = myCheck(l, check)
		if !isCorrect {
			t.Errorf("Remove() error\n")
		}
	}

	//------------------------------------------------
	// Single element list tests
	//------------------------------------------------
	// Init on non-empty list
	l.Init()
	if l.Front() != nil || l.Back() != nil || l.Len() != 0 {
		t.Errorf("Init() method error (non empty list)\n")
	}

	// list of single element PushBack - Remove - PushBack
	single := l.PushBack(42)

	if l.Remove(single) != 42 || l.Len() != 0 || l.Front() != nil {
		t.Errorf("Init() method error (non empty list)\n")
	}

	l.PushBack(77)
	isCorrect = myCheck(l, []int{77})
	if !isCorrect {
		t.Errorf("PushBack after removing the only element\n")
	}

	//------------------------------------------------
	// Nill tests
	//------------------------------------------------
	l.PushBack(nil)

	if l.Remove(nil) != nil {
		t.Errorf("Remove() nil\n")
	}
}

func myPrint(l *mylist.List, s []int) {
	i := 0
	for e := l.Front(); e != nil; e = e.Next() {
		fmt.Printf("list %v, check %v \n", e.Value, s[i])
		i++
	}
}

func myCheck(l *mylist.List, s []int) bool {
	isCorrect := true
	if l.Len() != len(s) {
		fmt.Printf("Len() = %d, want %d", l.Len(), len(s))
		return false
	}
	i := 0
	for e := l.Front(); e != nil; e = e.Next() {
		if e.Value != s[i] {
			isCorrect = false
			fmt.Printf("list %v, check %v \n", e.Value, s[i])
		}
		i++
	}
	return isCorrect
}
