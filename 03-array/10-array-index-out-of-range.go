package main

import "fmt"

func main() {
	var arr = [3]int{10, 20, 30}

	fmt.Println(arr)

	arr[3] = 40
}

// Output
// 03-array/10-array-index-out-of-range.go:10:6: invalid argument: index 3 out of bounds [0:3]