package main

import "fmt"

func main() {
	// Array Declaration
	var arr [5]int

	arr[0] = 1
	arr[1] = 2
	arr[2] = 3

	fmt.Println(arr)
}

// Output

// [1 2 3 0 0]

// Why zeros?
// Because Go initializes an array with the zero value of its element type.
// For int, the zero value is 0.