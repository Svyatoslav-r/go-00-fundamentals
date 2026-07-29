package main

import "fmt"

func main() {
	userIdList := []int{1, 2, 3}
	userIdList = append(userIdList, 4)
	fmt.Println(userIdList)
}
