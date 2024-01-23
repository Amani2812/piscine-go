package piscine

func ConcatParams(args []string) string {
	var result string
	for index, word := range args {
		if index == len(args)-1 {
			result = result + word
			continue
		}
		result = result + word + "\n"
	}
	return result
}
