package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	// Get the command-line arguments
	args := os.Args

	// Print the program name
	printStr(args[0])
	printChar('\n')

	// Print the arguments
	printStr("Arguments:\n")
	for i := 1; i < len(args); i++ {
		// Print the argument index
		printInt(i)
		printChar(':')

		// Print each character of the argument using z01
		for _, char := range args[i] {
			printRune(char)
		}

		// Print a new line
		printChar('\n')
	}
}

// Functions for character-by-character printing

func printStr(str string) {
	for _, char := range str {
		printRune(char)
	}
}

func printInt(num int) {
	// Convert the integer to a string and print each character
	printStr(string('0' + num))
}

func printRune(char rune) {
	z01.PrintRune(char)
}

func printChar(char rune) {
	z01.PrintRune(char)
}
