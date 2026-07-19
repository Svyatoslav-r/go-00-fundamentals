package main

import (
	morestrings "Golang/hello/morestings"
	"fmt"
	"io"

	"crypto/md5"

	"github.com/google/go-cmp/cmp"
)

func main() {
	fmt.Println(morestrings.ReverseRunes("Hello, Negoday Golangist!"))
	fmt.Println(cmp.Diff("Yee","Yee!"))

	h := md5.New();
	io.WriteString(h, "12345")
	fmt.Printf("%x", h.Sum(nil))
}