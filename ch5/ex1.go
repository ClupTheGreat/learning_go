package main

import (
	"errors"
	"fmt"
	"strconv"
)

func add(i int, j int) (int, error) {
	return i + j, nil
}
func subtract(i int, j int) (int, error) {
	return i - j, nil
}
func multiply(i int, j int) (int, error) {
	return i * j, nil
}
func divide(i int, j int) (int, error) {
	if j == 0 {
		return 0, errors.New("division by zero")
	}
	return i / j, nil
}

var opMap = map[string]func(int, int) (int, error){
	"+": add,
	"-": subtract,
	"*": multiply,
	"/": divide,
}

func main() {
	expressions := [][]string{
		{"2", "+", "3"},
		{"2", "-", "3"},
		{"2", "*", "3"},
		{"2", "/", "3"},
		{"2", "%", "3"},
		{"two", "+", "three"},
		{"5"},
		{"10", "/", "0"},
	}

	for _, expression := range expressions {
		if len(expression) != 3 {
			fmt.Println("illegal expression", expression)
			continue
		}

		element1, err := strconv.Atoi(expression[0])
		if err != nil {
			fmt.Println(err)
			continue
		}
		var operand string = expression[1]
		operandFunction, exists := opMap[operand]
		if !exists {
			fmt.Println("illegal operand")
			continue
		}
		element2, err := strconv.Atoi(expression[2])
		if err != nil {
			fmt.Println(err)
			continue
		}

		result, err := operandFunction(element1, element2)
		if err != nil {
			fmt.Println("Error", err)
			continue
		}
		fmt.Println(result)

	}
}
