package main

import "fmt"

func main() {
	serverStatus := map[string]string{
		"server-1": "Running",
		"server-2": "stopped",
		"server-3": "running",
	}

	for key, value := range serverStatus {
		fmt.Printf("Server: %s, Status: %s\n", key, value)
	}
}
