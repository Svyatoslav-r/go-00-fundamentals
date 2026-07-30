package main

import (
	"math/rand"

	"golang.org/x/tour/pic"
)

func main() {
	pic.Show(Pic)
}

func Pic(dx, dy int) [][]uint8 {
	picture := make([][]uint8, dy)
	for i := 0; i < dy; i++ {
		row := make([]uint8, dx)
		for j := 0; j < dx; j++ {
			row[j] = uint8(rand.Intn(255))
		}
		picture[i] = row
	}

	return picture
}
