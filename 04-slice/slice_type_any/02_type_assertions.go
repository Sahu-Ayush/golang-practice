package main

import "fmt"

func main() {
	values := []any{
		10,
		"Hello",
		3.14,
		true,
	}

	value := values[0]
	
	number, ok := value.(int)

	if ok {
		fmt.Println("Number", number)
	}

}