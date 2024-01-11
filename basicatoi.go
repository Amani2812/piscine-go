package piscine

func BasicAtoi(str string) int {
	var result int
	for _, strDigit := range str {
		
		result = result*10 + int(strDigit-'0')
	}
	return result
}
