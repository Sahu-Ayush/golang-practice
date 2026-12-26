// Three ways to create a zero-length slice

package main

import "fmt"

func main() {
    // 1. Nil slice
    var a []int

    // 2. Empty slice literal
    b := []int{}

    // 3. Empty slice using make
    c := make([]int, 0)

    fmt.Println(a) // []
    fmt.Println(b) // []
    fmt.Println(c) // []

	fmt.Println(a == nil) // true
	fmt.Println(b == nil) // false
	fmt.Println(c == nil) // false
}