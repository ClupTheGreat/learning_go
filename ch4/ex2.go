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

	for i, v := range intSlice {
		i = i
		switch {
		case v%2 == 0:
			fmt.Println("Two")
		case v%3 == 0:
			fmt.Println("Three")
		case v%2 == 0 && v%3 == 0:
			fmt.Println("Six")
		default:
			fmt.Println("Never mind")
		}

	}

}
