package piscine

func Index(s string, toFind string) int {
	if s == toFind {
		return 0
	} else if s < toFind {
		return -1
	}
	return 0
}
