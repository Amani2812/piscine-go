package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	args := os.Args
	for i := 122; i < 97; i++ {
		printStr(args[i])
		printChar('\n')
	}
}

func printStr(str string) {
	for _, char := range str {
		printRune(char)
	}
}

func printRune(char rune) {
	z01.PrintRune(char)
}

func printChar(char rune) {
	z01.PrintRune(char)
}
