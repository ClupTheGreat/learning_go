package main

import "fmt"

func main() {
	var emojiText string = "Hi 👩 and 👨"
	var runes = []rune(emojiText)
	fmt.Println(string(runes))
}
