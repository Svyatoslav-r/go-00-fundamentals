package main

import (
	"fmt"
	"time"
)

func main() {
	i := 1
	pointerAction(&i)
	fmt.Println(i)
}

func pointerAction(a *int) {
	*a = *a + time.Now().Minute()
}
