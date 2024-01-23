package piscine

func SplitWhiteSpaces(s string) []string {
	var words []string
	currentWord := ""

	isWhiteSpace := func(char byte) bool {
		return char == ' ' || char == '\t' || char == '\n'
	}
	for i := 0; i < len(s); i++ {
		char := s[i]

		if isWhiteSpace(char) {
			if currentWord != "" {
				words = append(words, currentWord)
				currentWord = ""
			}
		} else {
			currentWord += string(char)
		}
	}
	if currentWord != "" {
		words = append(words, currentWord)
	}
	return words
}
