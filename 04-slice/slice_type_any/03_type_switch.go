package main

import "fmt"

func main(){

	values := []any{
		10,
		"hello",
		3.14,
		true,
	}

	for _, value := range values {
		// This is special type-switch syntax.
		// It checks the concrete type stored inside value and declares v for use in the switch cases
		switch v := value.(type) {
		case int:
			fmt.Println("Integer: ", v)
		case string:
			fmt.Println("String: ", v)
		case float64:
			fmt.Println("Float64: ", v)
		case bool:
			fmt.Println("Bool: ", v)
		default:
			fmt.Println("Unknow Type")
		}
	}

}