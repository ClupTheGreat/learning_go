package main

import (
	"fmt"
)

func prefixer(prefix string) func(string) string {
	return func(resultString string) string {
		return prefix + " " + resultString
	}
}

func main() {
	prefix_string := prefixer("Hello_World")
	fmt.Println(prefix_string("body_1"))
}
