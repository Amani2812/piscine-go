package piscine

func IsNumeric(s string) bool {
	str := []rune(s)
	for _, char := range str {
		if !(char >= 48 && char <= 57) {
			return false
		}
	}
	return true
}

// //str := [](s)
// for i := 0; i < len(s); i++ {
// 	if !(((s[i]) >= 97 && (s[i]) <= 122) || ((s[i]) >= 65 && (s[i]) <= 90) || ((s[i]) >= 48 && (s[i]) <= 57)) {
// 		return false
// 	}
// }
// return true
