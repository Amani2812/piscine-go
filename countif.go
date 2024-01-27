package piscine

func CountIf(f func(string) bool, tab []string) int {
	var result int
	for _, s := range tab {
		if f(s) {
			result = result + 1
		}
	}
	return result
}
                