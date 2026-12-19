package main

import "fmt"

func main() {
	// Application Configuratin=on
	const appName = "CloudMonitor"
	const maxConection int = 100

	var serverName string = "gcp-prod-server"
	var cpuCount int = 4
	var memoryGB float64 = 16
	var isRunning bool = true
	var environment string = "production"
	var totalMemory int = 16

	fmt.Println("Application: ", appName)
	fmt.Println("Server: ", serverName)
	fmt.Println("CPU; ", cpuCount)
	fmt.Println("Memory: ", memoryGB)
	fmt.Println("Running: ", isRunning)
	fmt.Println("Environment: ", environment)
	fmt.Println("Connection: ", maxConection)
	fmt.Println("Memory (MB): ", float64(totalMemory)*float64(1024))
}
