package main

import (
	"fmt"
	"time"
)

func task(name string) {
	for i := 1; i <= 3; i++ {
		fmt.Println(name, ":", i)
		time.Sleep(time.Second)
	}
}

// Without goroutines, the tasks will run sequentially, meaning that task "B" will only start after task "A" has completed. This can lead to inefficient use of time if one task takes significantly longer than the other. By using goroutines, we can run both tasks concurrently, allowing them to execute simultaneously and potentially reducing the overall execution time.
// To run the tasks concurrently, we can use the `go` keyword to start each task as a goroutine. This allows both tasks to run at the same time, and the output will interleave as they execute concurrently.
// func main() {
// 	task("A")
// 	task("B")
// }


// With goroutines, the tasks will run concurrently, meaning that both task "A" and task "B" will start at the same time. This allows for more efficient use of time, as both tasks can execute simultaneously. The output will interleave as both tasks run concurrently, and the total execution time may be reduced compared to running the tasks sequentially.	
func main() {
	go task("A")
	task("B")
}