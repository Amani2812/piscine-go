package piscine

func StrLen(s string) int {
	count := 0
	runes := []rune(s)
	for i := 0; i < len(runes); i++ {
		count++
	}
	return count
}
