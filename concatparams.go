package piscine

func ConcatParams(args []string) string {
	var result string
	for _, word := range args {
		result = result + word + "\n"
	}
	return result
}
