package main

import "fmt"

func main() {
	cpuUsage := 84

	if op := cpuUsage > 80; op {
		fmt.Println("High CPU usage")
	}

	fmt.Println("Monitoring completed")
}