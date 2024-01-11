package piscine

func BasicAtoi2(str string) int {

	var result int
	for _, strDigit := range str {
		if !(strDigit >= '0' && strDigit <= '9') {
			return 0
		}
		
		result = result*10 + int(strDigit-'0')
	}
	return result
}