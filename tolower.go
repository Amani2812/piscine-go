package piscine

func ToLower(s string) string {
	var result string // result := "";
	var i int = 0     // i:= 0;
	for ; i < len(s); i++ {
		if s[i] >= 65 && s[i] <= 90 {
			result += string(s[i] + 32)
		} else {
			result += string(s[i]) // result = result + string(s[i])
		}
	}
	return result
}
