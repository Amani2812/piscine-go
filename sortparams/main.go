package main

import (
	"os"

	"github.com/01-edu/z01"
)

func printArgumentsInAsciiOrder(arguments []string) {
	for i := 0; i < len(arguments)-1; i++ {
		for j := i + 1; j < len(arguments); j++ {
			if totalAsciiValue(arguments[i]) > totalAsciiValue(arguments[j]) {
				arguments[i], arguments[j] = arguments[j], arguments[i]
			}
		}
	}

	for _, arg := range arguments {
		for _, char := range arg {
			z01.PrintRune(char)
		}
		z01.PrintRune('\n')
	}
}

func totalAsciiValue(s string) int {
	sum := 0
	for _, char := range s {
		sum += int(char)
	}
	return sum
}

func main() {
	// Exclude the program name and sort the remaining arguments
	arguments := os.Args[1:]
	printArgumentsInAsciiOrder(arguments)
}
