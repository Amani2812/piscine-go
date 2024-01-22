package piscine

func MakeRange(min, max int) []int {
	var answer []int
	for i := min; i < max; i++ {
		answer = make(answer, i)
	}
	return answer

}