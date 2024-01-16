package piscine

func IsUpper(s string) bool {
	runes := []rune(s)

	for i := range s {
		if runes[i] >= 65 && runes[i] <= 90 {
			return false
		} else if runes[i] >= 97 && runes[i] <= 122 {
			return true
		}
	}
	return true
}
