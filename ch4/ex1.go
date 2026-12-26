package main

import (
	"fmt"
	"math/rand/v2"
)

func main() {
	var intSlice []int

	for i := 0; i < 100; i++ {
		var randomNumber int = rand.IntN(100)
		intSlice = append(intSlice, randomNumber)
	}
	fmt.Println(intSlice)
}
