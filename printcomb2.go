package piscine

import "github.com/01-edu/z01"

func PrintComb2() {
	for i := '0'; i <= 98; i++ {
		for j := i + 1; j <= 99; j++ {
			z01.PrintRune("%02d %02d, ", i, j)
		}
	}
	z01.PrintRune()
}
