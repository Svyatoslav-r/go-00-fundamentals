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
	p := &i
	p.x = 4
	fmt.Println(i)
	fmt.Println(i.s)
}
