package ds

type llNode[T any] struct {
	value T
	next *llNode[T]
	prev *llNode[T]
}

// LinkedList is a doubly linked list.
type LinkedList[T any] struct {
	left *llNode[T]
	right *llNode[T]
	size int
}

// Left returns the leftmost value, or false if the list is empty.
func (l *LinkedList[T]) Left() (T, bool) {
	var zero T
	if l.size == 0 {
		return zero, false
	}
	return l.left.value, true
}

// Right returns the rightmost value, or false if the list is empty.
func (l *LinkedList[T]) Right() (T, bool) {
	var zero T
	if l.size == 0 {
		return zero, false
	}
	return l.right.value, true
}

// PushLeft adds v to the left end and returns the new length.
func (l *LinkedList[T]) PushLeft(v T) int {
	l.left = &llNode[T]{
		value: v,
		next: l.left,
	}
	if l.left.next != nil {
		l.left.next.prev = l.left
	} else {
		l.right = l.left
	}
	l.size++
	return l.size
}

// PopLeft removes and returns the leftmost value, or false if the list is empty.
func (l *LinkedList[T]) PopLeft() (T, bool) {
	var zero T
	if v, found := l.Left(); found {
		if l.left.next != nil {
			l.left.next.prev = nil
		} else {
			l.right = nil
		}
		l.left = l.left.next
		l.size--
		return v, true
	}
	return zero, false
}

// PushRight adds v to the right end and returns the new length.
func (l *LinkedList[T]) PushRight(v T) int {
	l.right = &llNode[T]{
		value: v,
		prev: l.right,
	}
	if l.right.prev != nil {
		l.right.prev.next = l.right
	} else {
		l.left = l.right
	}
	l.size++
	return l.size
}

// PopRight removes and returns the rightmost value, or false if the list is empty.
func (l *LinkedList[T]) PopRight() (T, bool) {
	var zero T
	if v, found := l.Right(); found {
		if l.right.prev != nil {
			l.right.prev.next = nil
		} else {
			l.left = nil
		}
		l.right = l.right.prev
		l.size--
		return v, true
	}
	return zero, false
}

// Clear removes all values.
func (l *LinkedList[T]) Clear() {
	l.left = nil
	l.right = nil
	l.size = 0
}

// IsEmpty reports whether the list is empty.
func (l *LinkedList[T]) IsEmpty() bool {
	return l.Len() == 0
}

// Len returns the number of values.
func (l *LinkedList[T]) Len() int {
	return l.size
}

// DrainQueue processes values from right to left. fn can enqueue values;
// returning false stops processing.
func (l *LinkedList[T]) DrainQueue(fn func(cur T, push func(T)) bool) {
	for !l.IsEmpty() {
		v, _ := l.PopRight()
		if !fn(v, func(n T) {
			l.PushLeft(n)
		}) {
			break
		}
	}
}

// DrainStack processes values from left to right. fn can push values;
// returning false stops processing.
func (l *LinkedList[T]) DrainStack(fn func(cur T, push func(T)) bool) {
	for !l.IsEmpty() {
		v, _ := l.PopLeft()
		if !fn(v, func(n T) {
			l.PushLeft(n)
		}) {
			break
		}
	}
}

// NewLinkedList returns a list of the given items, first item on the left.
func NewLinkedList[T any](items ...T) LinkedList[T] {
	ret := LinkedList[T]{size: 0}
	for _, i := range items {
		ret.PushRight(i)
	}
	return ret
}
