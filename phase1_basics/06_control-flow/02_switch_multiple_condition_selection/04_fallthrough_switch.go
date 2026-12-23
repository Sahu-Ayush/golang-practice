package main

import "fmt"

func main() {
	status := "running"

	switch status {
	case "running":
		fmt.Println("Server is running")
		fallthrough
	case "stopped":
		fmt.Println("Server is stopped")
	case "failed":
		fmt.Println("Server has failed")
	}
}
