package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	// Get the command-line arguments
	args := os.Args

	// Print the arguments
	for i := 1; i < len(args); i++ {
		// Print each argument on a new line
		printStr(args[i])
		printChar('\n')
	}
}

// Functions for character-by-character printing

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
