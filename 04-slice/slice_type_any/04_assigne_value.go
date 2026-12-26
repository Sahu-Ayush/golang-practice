package main

import "fmt

values := []any{
    10,
    "Go",
    20,
}

values[0] = "Hello"

fmt.Println(values)