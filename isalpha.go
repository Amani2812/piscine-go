package piscine

func IsAlpha(s string) bool {
	str := []rune(s)
	for _, char := range str {
		if char < 1 || char > 255 {
			return false
		} else if char == 0 {
			return true
		}
	}
	return true
}
