package piscine

func NRune(s string, n int) rune {
	for i := 0; i < len(s); i++ {
		if i == n {
			return rune(s[i-1])
		}
	}
	return 0
}
