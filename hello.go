package main

import (
	"fmt"
	"time"
)

type userProfile struct {
	Name, LastName string
	Birtday        time.Time
	Email          string
}

func main() {
	userList := make(map[int]userProfile)
	birthday, err := time.Parse("2006-01-02", "1994-10-28")
	if err != nil {
		fmt.Println("Ошибка парсинга даты:", err)
		return
	}
	userList[1] = userProfile{
		"Петя",
		"Пупкин",
		birthday,
		"pup@petya.ru",
	}
	fmt.Println(userList)
}
