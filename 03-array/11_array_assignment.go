// Array is value type

package main

import "fmt"

func main() {
	// var arr [3]int
	// arr[0] = 10
	// arr[1] = 20
	// arr[2] = 30
	// fmt.Println(arr)

	arrA := [3]string{"a", "b", "c",}
	arrB := arrA

	arrB[1] = "XYZ"
	
	fmt.Println(arrA)
  fmt.Printf("%s, as Array is value type\n", arrB)
}

// Output
// [a b c]
// [a XYZ c], as Array is value type