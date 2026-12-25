package main

import "fmt"

func main() {
	sourceSlice := []string{"A", "B", "C",}
	fmt.Println(sourceSlice)
	fmt.Println(len(sourceSlice))
	fmt.Println(cap(sourceSlice))

	var destSlcie []string
	copy(destSlcie, sourceSlice)
	fmt.Println(destSlcie)
	fmt.Println(len(destSlcie))
	fmt.Println(cap(destSlcie))

	destSlcieB := make([]string, len(sourceSlice))
	copy(destSlcieB, sourceSlice)
	fmt.Println(destSlcieB)
	fmt.Println(len(destSlcieB))
	fmt.Println(cap(destSlcieB))

}

// Output
// [A B C]
// 3
// 3
// []
// 0
// 0
// [A B C]
// 3
// 3