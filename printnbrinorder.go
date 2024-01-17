package piscine

import "github.com/01-edu/z01"

func PrintNbrInOrder(n int) {
	var digitCounts [10]int
	if n == 0 {
		z01.PrintRune('0')
	}
	for n > 0 {
		digit := n % 10
		digitCounts[digit]++
		n /= 10
	}
	for i := 0; i < 10; i++ {
		for j := 0; j < digitCounts[i]; j++ {
			z01.PrintRune(rune(i) + '0')
		}
	}
}
