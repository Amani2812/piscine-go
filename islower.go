package piscine

func IsLower(s string) bool {
	str := []rune(s)
	for _, char := range str {
		if char < 97 || char > 122 {
			return false
		}
	}
	return true
}
