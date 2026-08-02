package main

import "fmt"

func main() {
	phoneList := make(map[string]string)
	phoneList["Petr"] = "7788"
	phoneList["Darya"] = "7789"
	fmt.Println(phoneList)
}
