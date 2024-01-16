package piscine

func Concat(str1 string, str2 string) string {
	if len(str1) >= len(str2) {
		return str1
	} else {
		return str2
	}
}
