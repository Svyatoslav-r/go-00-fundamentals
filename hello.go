package main

import (
	"fmt"
	"math/rand"
)

const MapSizeX = 16
const MapSizeY = 16

type dotPosition struct {
	x, y int
}
type dotList struct {
	dots []dotPosition
}

func (firstDot *dotPosition) Randfill() {
	firstDot.x = rand.Intn((MapSizeX - 1))
	firstDot.y = rand.Intn((MapSizeY - 1))
}

func (dl *dotList) RandFill(dotCount int) {
	for i := 0; i < dotCount; i++ {
		dot := dotPosition{}
		dot.Randfill()
		dl.dots = append(dl.dots, dot)
	}
}

func (dl dotList) IsHaveDot(x, y int) bool {
	for _, v := range dl.dots {
		if v.x == x && v.y == y {
			return true
		}
	}
	return false
}

func RenderMap(dl dotList) {
	for y := 0; y < (MapSizeY - 1); y++ {

		fmt.Print("|")
		for x := 0; x < (MapSizeX - 1); x++ {
			var cellValue = "="
			if dl.IsHaveDot(x, y) {
				cellValue = "*"
			}
			fmt.Print(cellValue)
		}
		fmt.Print("|")
		fmt.Print("\n")
	}
}

func main() {
	dl := dotList{}
	dl.RandFill(12)
	RenderMap(dl)
}
