package main

import "fmt"

func main() {
	day := "Sunday"

	switch day {
	case "Saturday", "Sunday":
		fmt.Println("Weekend!")
	default:
		fmt.Println("Weekdays")
	}
}