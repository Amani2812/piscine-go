package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	var programName string = os.Args[0] 
	// says the program name and starting from 0 also its an array

	for index, char := range programName { 
		// talking about the indec and characters in the prog name
		if index <= 1 { // starting after whatever number
			continue // carrying on from whatever number
		}
		z01.PrintRune(char)
	}
	z01.PrintRune('\n') // new line
}
