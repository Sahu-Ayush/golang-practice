package main

import "fmt"

const (
	Reset  = "\033[0m"
	Red    = "\033[031m"
	Green  = "\033[032m"
	Yellow = "\033[033m"
)

func main() {
	cpuUsage := 78

	switch { // no expression to evaluate with switch directive
	case cpuUsage >= 90:
		fmt.Printf(Red+"Critical - %d\n"+Reset, cpuUsage)
	case cpuUsage >= 75:
		fmt.Printf(Yellow+"Warning - %d\n"+Reset, cpuUsage)
	default:
		fmt.Printf(Green+"Normal - %d\n"+Reset, cpuUsage)
	}
}
