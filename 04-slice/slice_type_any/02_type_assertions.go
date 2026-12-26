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
	
	fmt.Println("value: ", value)

	number, ok := value.(int)
	fmt.Println("value.(int): ", value.(int))
	if ok {
		fmt.Println("Number", number)
	}

}