package main

import (
	"github.com/01-edu/z01"
)

func setPoint(ptr int) {
	ptr.x = 42
	ptr.y = 21
}

func main() {
	points := &point{}

	setPoint(points)

	z01.PrintRune("x = %d, y = %d\n", points.x, points.y)
}
