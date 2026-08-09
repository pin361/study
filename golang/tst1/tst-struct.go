package main

import (
	"fmt"
)

type Test struct {
	a int32
	b int32
}

func (t *Test) Sum(a, b int32) {
	t.a += a
	t.b += b
}

func (t *Test) Print() {
	fmt.Printf("a=%d, b=%d\n", t.a, t.b)
}

func main() {
	test := Test{10, 20}

	test.Sum(20, 30)

	test.Print()
}
