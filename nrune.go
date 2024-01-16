package piscine

func NRune(s string, n int) rune {
	if n > len(s) || n < 0 {
		return 0
	}
	
	for index, char := range s {
		if index == n-1 {
			return char
		} 
	}
	return 0
}

