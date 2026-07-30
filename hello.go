package main

import "fmt"

func main() {
	userIdList := []int{1, 2, 3, 12}

	for i, v := range userIdList {
		fmt.Printf("index: %d, value: %d\n", i, v)
	}
}
