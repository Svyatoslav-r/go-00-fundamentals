package main

import "fmt"

func main() {
	userIdList := make([]int, 3, 5)
	userIdList = userIdList[0:4] // добавляем 4ый 0
	for i := 1; i < 5; i++ {
		userIdList = append(userIdList, i)
	}
	fmt.Println(userIdList)
}
