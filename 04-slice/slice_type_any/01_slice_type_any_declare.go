// any — Slice containing different types

package main

import "fmt"

func main() {

	values := []any{
	10,
	"Hello",
	3.14,
	true,
	}

	fmt.Println(values)

}
