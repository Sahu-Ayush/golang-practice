// break — Exit the loop immediately.

package main

import "fmt"

func main() {
	for i := 1; i <= 5; i++ {
		if i >= 3 {
			break
		}
		fmt.Println(i)
	}
}

// Output

// 1
// 2
