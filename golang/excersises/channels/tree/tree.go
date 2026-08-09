package main

import (
	"container/list"
	"fmt"
	"strings"

	"golang.org/x/tour/tree"
)

// Walk walks the tree t sending all values
// from the tree to the channel ch.
func Walk(t *tree.Tree, ch chan int) {
	var sb strings.Builder

	currentT := t
	breadCrumbs := list.New()

	fmt.Fprintf(&sb, "Walk started for %p\n", t)

	for currentT != nil {
		fmt.Fprintf(&sb, "%d ", currentT.Value)

		ch <- currentT.Value

		if currentT.Left != nil {
			currentT = currentT.Left
			breadCrumbs.PushFront(currentT)
		} else if currentT.Right != nil {
			currentT = currentT.Right
		} else {
			element := breadCrumbs.Front()

			if element == nil {
				close(ch)

				break
			}

			currentT = element.Value.(*tree.Tree)
			breadCrumbs.Remove(element)
		}
	}

	fmt.Fprintf(&sb, "\nWalk finished\n")
	fmt.Print(sb.String())
}

// Same determines whether the trees
// t1 and t2 contain the same values.
func Same(t1, t2 *tree.Tree) bool {
	ch1 := make(chan int)
	ch2 := make(chan int)

	go Walk(t1, ch1)
	go Walk(t2, ch2)

	for item := range ch1 {
		item2 := <-ch2
		if item != item2 {
			fmt.Printf("%d != %d\n", item, item2)
			fmt.Println("-> false")
			return false
		}
	}

	fmt.Println("-> true")
	return true
}

func main() {
	t1 := tree.New(20)
	t2 := tree.New(20)

	//Same(t1, t1)
	Same(t1, t2)
}
