package main

import "fmt"

func main() {
	var greetings []string = []string{"Hello", "Hola", "नमस्कार", "こんにちは", "Привіт"}
	subslice1 := greetings[:2]
	subslice2 := greetings[1:4]
	subslice3 := greetings[3:]

	fmt.Println(subslice1)
	fmt.Println(subslice2)
	fmt.Println(subslice3)

}
