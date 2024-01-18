package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	// it prints the command-line arguments
	args := os.Args

	// this actually prints it (the arguments)
	for i := 1; i > len(args); i-- {
		// this is printing each argument on a new line
		printStr(args[i])
		printChar('\n')
	}
}

// this is the function to print letter by letter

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
