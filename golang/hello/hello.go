package main

import (
	"fmt"
	"log"

	"greetings"
)

var names = []string{"Mr. Anderson", "Sara", "Cody", ""}

func print(msg string, err error) {
	log.SetPrefix("greetings: ")
	log.SetFlags(0)

	if err != nil {
		log.Fatalln(err)
	}

	fmt.Println(msg)
}

func printHellos(greets map[string]string, err error) {
	for name := range greets {
		print(greets[name], err)
	}
}

func main() {
	print(greetings.Hello("Mr. Anderson"))

	printHellos(
		greetings.Hellos(names),
	)
}
