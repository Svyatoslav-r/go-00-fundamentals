package main

import (
	"fmt"
)

type Burda struct {
	x int
	y int
	s string
}

func main() {
	i := Burda{1, 2, "Hello"}
	fmt.Println(i)
}
