package piscine

func AlphaCount(s string) int {
	runes := []rune(s)

	counter := 0
	
	for i := range s {
		if runes [i] >= 65 && runes [i] <= 90 || runes[i] >= 97 && runes[i] <= 122 {
			counter++
			i++
		}
	}
	return counter
}