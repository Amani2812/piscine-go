package piscine

import "sort"

func Abort(a, b, c, d, e int) int {
	result := []int{a, b, c, d, e}
	sort.Ints(result)
	return result[2]
}
