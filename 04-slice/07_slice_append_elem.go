package main

import "fmt"

func main() {
	num := []int{10, 20, 30}

	num = append(num, 40)

	fmt.Println(num)
}
