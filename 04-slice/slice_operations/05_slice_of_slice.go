package main

import "fmt"

func main() {
	slcStr := []string{"A", "B", "C", "D", "E", "F",}

	slcOfSlc := slcStr[1:4]

	fmt.Println(slcStr)
	fmt.Println(slcOfSlc)
}