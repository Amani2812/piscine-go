package piscine

func MakeRange(min, max int) []int {
	var zerovalueint []int

	if min >= max {
		return zerovalueint
	} else {
		return []int{}
	}
}

// arrLength := max - min
// answer := make([]int, arrLength)
// var answer []int
// for i := min; i < max; i++ {
// 	answer = make(answer, i)
// }
// return answer
