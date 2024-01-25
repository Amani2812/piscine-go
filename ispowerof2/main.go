package main

import (
	"os"
	"strconv"
	"github.com/01-edu/z01"
)

func printStr(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
	z01.PrintRune('\n')
}

func main() {
	args := os.Args[1:]
	if len(args) > 1 || len(args) == 0 {
		return
	}
	number := args[0]
	intnumber, err := strconv.Atoi(number)
	if err != nil {
		// ... makes error
		panic(err)
	}

	x := intnumber & (intnumber - 1)
	if x == 0 {
		printStr("true")
	} else {
		printStr("false")
	}
}
