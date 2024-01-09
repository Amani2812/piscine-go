package piscine

import (
	"fmt"
	"github.com/01-edu/z01"
)

func PrintNbr(n int) {
	if n < 0 {
		z01.PrintRune('-')
		n *= -1
	} else if n == 0 {
		z01.PrintRune('0')
		return
	}

	printDigits(n)
}

func printDigits(n int) {
	if n/10 != 0 {
		printDigits(n / 10)
	}
	z01.PrintRune(rune(n%10 + '0'))
}

func main() {
	PrintNbr(-123)
	PrintNbr(0)
	PrintNbr(123)
	z01.PrintRune('\n')
}
