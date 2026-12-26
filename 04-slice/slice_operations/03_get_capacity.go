package main

import "fmt"

func main() {
	slc := []int{10, 20, 30, 40,}
	fmt.Println(len(slc))

	slcStr := []string{}
	fmt.Println(len(slcStr))

	slcStr = append(slcStr, "ABC")
	fmt.Println(len(slcStr))
	fmt.Println(cap(slcStr))

	var slcBinary []int
	fmt.Println(len(slcBinary))
	fmt.Println(slcBinary)
	slcBinary = append(slcBinary, 1010)
	slcBinary = append(slcBinary, 0101)
	slcBinary = append(slcBinary, 1111)
	fmt.Println(len(slcBinary))
	fmt.Println(cap(slcBinary))
	fmt.Println(slcBinary)

	slcMake := make([]string,0)

	fmt.Println(len(slcMake))
	fmt.Println(cap(slcMake))
	fmt.Println(slcMake)

	slcMakeA := make([]string, 0, 15)

	fmt.Println(len(slcMakeA))
	fmt.Println(cap(slcMakeA))
	fmt.Println(slcMakeA)
}

// output
// 4
// 0
// 1
// 2
// 0
// []
// 3
// 4
// [1010 65 1111]
// 0
// 0
// []
// 0
// 15