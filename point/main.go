package main

import "github.com/01-edu/z01"

type points struct {
	x string
	y string
}

func printStr(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
	z01.PrintRune('\n')
}

func setPoint(ptr *points) {
	ptr.x = "42"
	ptr.y = "21"
}

func main() {
	stuff := points{}

	setPoint(&stuff)

	result := "x = " + stuff.x + " , y = " + stuff.y

	printStr(result)
}
