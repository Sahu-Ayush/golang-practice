package main

import "fmt"

func main() {
	emptySlc := make([]int,0,10)
	fmt.Println(emptySlc)
	fmt.Println(len(emptySlc))
	fmt.Println(cap(emptySlc))

	emptySlcLenZero := make([]int,0)
	fmt.Println(emptySlcLenZero)
	fmt.Println(len(emptySlcLenZero))
	fmt.Println(cap(emptySlcLenZero))

	SlcLen := make([]int,2,)
	fmt.Println(SlcLen)
	fmt.Println(len(SlcLen))
	fmt.Println(cap(SlcLen))
}

// Output
// []
// 0
// 10
// []
// 0
// 0
// [0 0]
// 2
// 2