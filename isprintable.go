package piscine

func IsPrintable(s string) bool {
	str := []rune(s)
	for _, char := range str {
		if !(char >= 32 && char <= 126 ) {
			return false
		}
	}
	return true
}
