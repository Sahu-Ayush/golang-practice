package main

import "fmt"

func main() {
	str := "Go"

	for i, character := range str {
		fmt.Println(i, character, string(character))
	}
}
