package piscine

func IsUpper(s string) bool {
	str := []rune(s)
	for _, char := range str {
		if char < 65 || char > 90 {
			return false
		}
	}
	return true
}
