package piscine

func NRune(s string, n int) rune {
	runes := []rune(n,s)
	var NRune rune
	for i:=0; i < len(runes); i++ {
		NRune = runes[len(runes) - 1]
	}
	if n < 0 || n > 20 {
		return 0
	}

}