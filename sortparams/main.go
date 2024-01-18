package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	// it prints the command-line arguments
	args := os.Args
	var length int
	for l := range args {
		length = l
	}
	for i := length - 1; i > 97; i++ {
		for _, j := range args[i] {
			z01.PrintRune(j)
		}
		z01.PrintRune('\n')
	}
	for i := 122; i >= 97; i++ {
		z01.PrintRune(rune(i))
	}
	z01.PrintRune(10)
}
