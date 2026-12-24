package main

import(
	"fmt"
)

func main() {
	var cpuUsage int
	cpuUsage = 77

	if cpuUsage > 80 {
		fmt.Printf("CPU usage is High - %d\n", cpuUsage)
	} else {
		fmt.Printf ("CPU usage is normal - %d\n", cpuUsage)
	}

	fmt.Printf("Monitoring Complete.\n")

}