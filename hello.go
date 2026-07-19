package main

import (
	morestrings "Golang/hello/morestings"
	"crypto/md5"
	"fmt"
	"io"
	"math/rand"

	"github.com/google/go-cmp/cmp"
)

func main() {
	fmt.Println(morestrings.ReverseRunes("Hello, Negoday Golangist!"))
	fmt.Println(cmp.Diff("Yee","Yee!"))

	h := md5.New();
	io.WriteString(h, "12345")
	fmt.Printf("%x \n", h.Sum(nil))
	fmt.Println("Random number: ", rand.Intn(20))
}