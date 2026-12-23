package main

import(
	"fmt"
)

const (
	Reset  = "\033[0m"
	Red    = "\033[31m"
	Green  = "\033[32m"
	Yellow = "\033[33m"
	Blue   = "\033[34m"
)

func main(){
	var cpuUsage int

	fmt.Println("Enter CPU usage: ")
	fmt.Scanln(&cpuUsage)

	if cpuUsage >= 90 {
		fmt.Printf(Red + "Critical - CPU usage is %d\n" + Reset, cpuUsage)
	} else if cpuUsage >= 75 {
		fmt.Printf(Yellow + "Warning - CPU usage is %d\n" + Reset, cpuUsage)
	} else {
		fmt.Printf(Green + "Normal\n" + Reset)
	}

	fmt.Println("Monitoring Complete.")
}