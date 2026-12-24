package main

import (
	"fmt"
)

func main() {
	var env int

	fmt.Println("Please select env:")
	fmt.Printf("1 - Production\n2 - UAT\n3 - DEV\n")
	fmt.Scanln(&env)

	switch env {
	case 1:
		fmt.Println("Using production configuration")
	case 2:
		fmt.Println("Using UAT configuration")
	case 3:
		fmt.Println("Using development configuration")
	default:
		fmt.Println("Unknown environment")
	}
}
