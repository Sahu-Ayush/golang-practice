package main

import "fmt"

func main() {
	emptySlc := make([]string,0,10)
	fmt.Println(emptySlc)
	fmt.Println(len(emptySlc))
	fmt.Println(cap(emptySlc))
	emptySlcLenZero := make([]string,0)
	fmt.Println(emptySlcLenZero)
	fmt.Println(len(emptySlcLenZero))
	fmt.Println(cap(emptySlcLenZero))

}