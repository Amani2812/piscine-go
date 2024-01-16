package piscine

func IsUpper(s string) bool {
	runes := []rune(s)

	for i := range s {
		if runes[i] >= 65 && runes[i] <= 90 {
			return true
		} else if runes[i] >= 97 && runes[i] <= 122 {
			return false
		}
	}
	return true
}
