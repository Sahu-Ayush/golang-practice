package main

import (
	"fmt"
	"sort"
)

func main() {
	servers := map[string]string{
		"server-1": "Running",
		"server-2": "Stopped",
		"server-3": "Running",
	}

	// serverNames := make([]string,0)
	var serverNames []string

	for key := range servers {
		serverNames = append(serverNames, key)
	}

	sort.Strings(serverNames)

	for _, name := range serverNames {
		fmt.Println(name, servers[name])
	}
}
