package mylist

// --------------------------------------------------
//
//	Element structure and functions
//
// --------------------------------------------------
type Element struct {
	next *Element
	prev *Element

	list *List

	Value any
	// unexported fields of your choice
}

func (e *Element) Next() *Element {
	if e == nil {
		return nil // Edge-Case: return e.next will cause a nil pointer dereference panic if e.Next() called on a nil pointer
	}
	return e.next
}

// --------------------------------------------------
//
//	List structure and functions
//
// --------------------------------------------------
type List struct {
	head   *Element
	tail   *Element
	length int
	// unexported fields of your choice
}

func New() *List {
	return &List{} // head is nil, tail is nil, len is 0
}

func (l *List) Init() *List {
	l.head = nil
	l.tail = nil
	l.length = 0
	return l
}

func (l *List) Len() int {
	return l.length
}

func (l *List) Front() *Element {
	if l.length == 0 {
		return nil
	} else {
		return l.head
	}
}

// For the testing
func (l *List) Back() *Element {
	if l.length == 0 {
		return nil
	} else {
		return l.tail
	}
}

func (l *List) PushBack(v any) *Element {
	e := &Element{Value: v, list: l}

	if l.tail == nil {
		l.head = e
		l.tail = e
	} else {
		e.prev = l.tail
		l.tail.next = e
		l.tail = e
	}
	l.length++
	return e
}

func (l *List) InsertAfter(v any, mark *Element) *Element {
	e := &Element{Value: v, list: l}

	if l.length == 0 || mark == nil || mark.list != l {
		return nil
	}

	e.next = mark.next
	e.prev = mark

	//  Update the node that used to be after 'mark'
	if mark.next != nil {
		mark.next.prev = e
	} else {
		// mark was the tail, so 'e' is now the new tail
		l.tail = e
	}

	mark.next = e

	l.length++
	return e
}

func (l *List) Remove(e *Element) any {
	if e == nil || e.list != l || l.length == 0 {
		// e == nil must come first: Go evaluates || conditions from left to right.
		// In if e.list != l || l.length == 0 || e == nil, if e is nil, Go tries to read e.list before checking e == nil and panics.
		return nil
	}

	if e.prev == nil {
		// if e was a head: make next to be new head
		l.head = e.next
	} else {
		// [A] <-> [B] <-> [C]
		// e.prev.next = e.next == (A.next = C)
		e.prev.next = e.next
	}
	if e.next == nil {
		// if e was a tail: make previous to be new tail
		l.tail = e.prev
	} else {
		// if e in between: connect next and previous
		// [A] <-> [B] <-> [C]
		// e.next.prev = e.prev == (C.prev = A)
		e.next.prev = e.prev
	}

	// clean pointers
	e.next = nil
	e.prev = nil
	e.list = nil

	l.length--
	return e.Value
}

// A linked list is a linear data structure where elements are stored in separate objects called nodes,
// and each node points to the memory address of the next node in the sequence. Unlike arrays or slices,
// linked list elements do not sit next to each other in memory.

// - Nodes: Every item in the list is wrapped inside a node. A basic node holds two things:
//   the actual data value and a pointer to the next node.
// - Head: The list keeps track of the very first node using a starting pointer called the Head.
//   If the list is empty, the Head points to nil.
// - Tail: The final node in the chain points to nil. This signals that the list has ended.

// Types of Linked Lists
// - Singly Linked List: Each node points only to the next node in the sequence.
//   The last node points to nil, indicating the end of the list.
// - Doubly Linked List: Each node has two pointers: one pointing to the next node and another pointing to the previous node.
//   This allows traversal in both directions.
// - Circular Linked List: Similar to a singly linked list, but the last node points back to the first node, forming a loop.

// Linked lists are particularly useful in the following scenarios:
// 1. Dynamic Memory Allocation: Linked lists are ideal when the size of the data structure is not known
// in advance or changes frequently. Unlike arrays, linked lists do not require contiguous memory allocation, making them more flexible.
// 2. Efficient Insertions and Deletions: Linked lists excel in situations where frequent insertions and deletions are required. For example:
//    Implementing undo/redo functionality in text editors.
//    Managing browser history (back and forward navigation).
//    Handling task scheduling in operating systems.
//3. Implementation of Other Data Structures: Linked lists serve as the building blocks for more complex data structures like:
//    Stacks and queues.
//    Hash tables (for collision resolution using chaining).
//    Graphs (adjacency list representation).
// 4. Memory-Constrained Environments: In systems with limited memory, linked lists can be more efficient than arrays because they allocate memory only when needed.
