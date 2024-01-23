package piscine

func MakeRange(min, max int) []int {
	if min >= max {
		return []int(nil)
	}
	var zerovalueint []int = make([]int, max-min)
	var index int

	for index < max-min {
		zerovalueint[index] = min + index
		index++
	}
	return zerovalueint
}
