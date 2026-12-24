package main

import "fmt"

func main() {
	servers := []string{
		"server-01",
		"server-02",
		"server-03",
	}

	for index, value := range servers {
		fmt.Printf("Index: %d, Value: %s\n", index, value)
	}
}
