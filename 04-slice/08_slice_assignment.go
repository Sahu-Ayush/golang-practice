// Slice is reference base

package main

import "fmt"

func main() {
	slcA := []string{"A", "B", "C"}
	slcB := slcA

	slcB[1] = "xyz"

	fmt.Println(slcA)
	fmt.Println(slcB)
}

// Output
// [A xyz C]
// [A xyz C]