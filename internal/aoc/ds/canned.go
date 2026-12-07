package ds

func DrainQueue[T any](fn func (cur T, push func(T)) bool, start ...T) {
	l := NewLinkedList(start...)
	for !l.IsEmpty() {
		v, _ := l.PopRight()
		if !fn(v, func(n T) {
			l.PushLeft(n)
		}) {
			break
		}
	}
}

func DrainStack[T any](fn func (cur T, push func(T)) bool, start ...T) {
	l := NewLinkedList(start...)
	for !l.IsEmpty() {
		v, _ := l.PopLeft()
		if !fn(v, func(n T) {
			l.PushLeft(n)
		}) {
			break
		}
	}
}
