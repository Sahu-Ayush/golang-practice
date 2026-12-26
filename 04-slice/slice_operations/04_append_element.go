package main

import "fmt"

func main() {
	slc := []int{10, 20, 30, 40,}
	fmt.Println(len(slc))

	slcStr := []int{}
	fmt.Println(len(slcStr))
	slcStr = append(slcStr, 1212)
	fmt.Println(slcStr)
	fmt.Println(len(slcStr))

}