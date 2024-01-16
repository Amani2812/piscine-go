package piscine

func IsAlpha(s string) bool {
	str := []rune(s)
	for _, char := range str {
		if !((char  >= 97 && char <= 122) || (char>= 65 && char <= 90) || (char  >= 48 && char<= 57)){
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