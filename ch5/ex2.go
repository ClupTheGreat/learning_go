package main

import (
	"errors"
	"fmt"
	"os"
)

func fileLen(filePath string) (int, error) {
	// read a file and return  the number of bytes in the file
	loadedFile, err := os.ReadFile(filePath)
	if err != nil {
		return 0, errors.New("Invalid file name")
	}
	return len(loadedFile), nil
}

func main() {
	var exampleFileName1 string = "example_file.txt"
	var exampleFileName2 string = "ex1.go"

	fileLength1, err := fileLen(exampleFileName1)
	if err != nil {
		fmt.Println(err)
	}
	fileLength2, err := fileLen(exampleFileName2)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(fileLength1)
	fmt.Println(fileLength2)
}
