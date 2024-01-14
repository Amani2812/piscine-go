package piscine

func StrRev(s string) string {
	result := "" // var result string
	for i := len(s) - 1; i >= 0; i-- {
		result += string(s[i]) // same as result = result + string(s[i])
	}
	return result
}
