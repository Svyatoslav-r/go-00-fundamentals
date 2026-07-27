package main

import (
	"fmt"
	"runtime"
)

var initSecond int

func main() {
	// var welcomeText string

	// if initSecond < 30 {
	// 	welcomeText = "Hello, first half"
	// } else if initSecond >= 30 {
	// 	welcomeText = "Hello, second half"
	// }

	i := 22
	p := &i
	fmt.Println(p)
	fmt.Println(i)

	*p = 23
	fmt.Println(i)
	// showOs()
	// sqrt(4)

	//fmt.Println(welcomeText)

	// initSecond = time.Now().Second()
	// fmt.Println(morestrings.ReverseRunes("Hello, Negoday Golangist!"))
	// fmt.Println(cmp.Diff("Yee", "Yee!"))

	// h := md5.New()
	// io.WriteString(h, "12345")
	// fmt.Printf("%x \n", h.Sum(nil))
	// fmt.Println(math.Pi)
	// fmt.Println("Random number: ", rand.Intn(20))
	// fmt.Println("Example 2 + 2 =", add(2, 2))
	// fmt.Println(swap("world", "hello"))
	// fmt.Println(split(70))
	// fmt.Println("Second start:", initSecond)
	// printMore("ho-ho-ho", 5)
}

func add(x int, y int) int {
	return x + y
}

func swap(x, y string) (string, string) {
	return y, x
}

func split(sum int) (x, y int) {
	x = sum * 4 / 9
	y = sum - x
	return
}

func printMore(text string, printCount int) {
	for i := 0; printCount > i; i++ {
		println(text)
	}
}

func sqrt(x float64) (z float64) {
	z = 1

	for i := 1; z*z != x && i < 10; i++ {
		z -= (z*z - x) / (2 * z)
		fmt.Println(z)
	}
	return z
}
func showOs() {
	switch os := runtime.GOOS; os {
	case "darwin":
		fmt.Println("macOS.")
	case "linux":
		fmt.Println("Linux.")
	default:
		// freebsd, openbsd,
		// plan9, windows...
		fmt.Printf("%s.\n", os)
	}
}
