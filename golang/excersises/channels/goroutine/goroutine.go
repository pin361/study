package main

import (
	"fmt"
	"time"
)

func getDuration(idx time.Duration) time.Duration {
	return 100 * idx * time.Millisecond
}

func wrDuration(idx time.Duration, c chan time.Duration) {
	c <- getDuration(idx)
}

func rdDuration(c chan time.Duration) {
	fmt.Printf("duration=%v\n", <-c)
}

func say(s string, c chan time.Duration) {
	duration := <-c

	time.Sleep(duration)
	fmt.Println(s, duration)
}

func main() {
	n := 10
	c1 := make(chan time.Duration, n*n)

	for i := 1; i < n; i++ {
		go wrDuration(time.Duration(i), c1)
	}

	for i := 1; i < n; i++ {
		go say("world", c1)
	}

	time.Sleep(1000 * time.Millisecond)
}
