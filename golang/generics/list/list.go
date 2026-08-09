package main

import "fmt"

type List[T any] struct {
	next *List[T]
	val  T
}

func (l *List[T]) getTail() *List[T] {
	if l.next == nil {
		return l
	}

	return l.next.getTail()
}

func (l *List[T]) Add(item T) *List[T] {
	newList := List[T]{
		next: nil,
		val:  item,
	}

	tail := l.getTail()

	tail.next = &newList

	return l.next
}

func (l *List[T]) Print() {
	fmt.Printf("val: %v next: %p;\n", l.val, l.next)

	if l.next != nil {
		nextItem := l.next

		nextItem.Print()
	}
}

func main() {
	list := List[string]{}

	for i := range 100 {
		list.Add("val-" + fmt.Sprint(i))
	}

	list.Print()
}
