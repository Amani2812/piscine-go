package piscine

func AppendRange(min, max int) []int {
	// Check if min is greater than or equal to max
	if min >= max {
		return nil
	}
	// Create a slice named result with a length of max - min
	result := make([]int, max-min)
	for i := min; i < max; i++ {
		result[i-min] = i
	}

	return result
}
