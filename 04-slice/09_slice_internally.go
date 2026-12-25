// Slice internally
// A slice is a small data structure containing three things:

// 1. Pointer
// 2. Length
// 3. Capacity

package main

import "fmt"

func main() {
	slc := make([]int, 3, 5)

	fmt.Println("slc: ", slc)
	fmt.Println("len: ", len(slc))
	fmt.Println("capacity: ", cap(slc))

	fmt.Println("\nAppending element\n")
	slc = append(slc, 404)

	fmt.Println("slc: ", slc)
	fmt.Println("len: ", len(slc))
	fmt.Println("capacity: ", cap(slc))
}

// Output
// slc:  [0 0 0]
// len:  3
// capacity:  5

// Appending element

// slc:  [0 0 0 404]
// len:  4
// capacity:  5
// ┌─(~/mac-wd/gola