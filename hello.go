package main

import (
	"fmt"
)

func main() {
	i := [3]int{10, 20, 30}
	fmt.Println(i)

	var slice []int = i[1:3]
	fmt.Println(slice)
}
