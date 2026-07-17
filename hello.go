package main

import (
	morestrings "Golang/hello/morestings"
	"fmt"

	"github.com/google/go-cmp/cmp"
)

func main() {
	fmt.Println(morestrings.ReverseRunes("Hello, Negoday Golangist!"))
	fmt.Println(cmp.Diff("Yee","Yee!"))
}