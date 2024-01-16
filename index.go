package piscine

func Index(s, subString string) int {
	for i := 0; i <= len(s)-len(subString); i++ {
		if s[i:i+len(subString)] == subString {
			return i
		}
	}
	return -1
}
