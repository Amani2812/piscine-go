package piscine

func ToUpper(s string) string {
	var result string // result := "";
	var i int = 0     // i:= 0;
	for ; i < len(s); i++ {
		if s[i] >= 97 && s[i] <= 122 {
			result += string(s[i] - 32)
		} else {
			result += string(s[i]) // result = result + string(s[i])
		}
	}
	return result
}
