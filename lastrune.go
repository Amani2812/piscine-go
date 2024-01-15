package piscine

func LastRune(s string) rune {
	runes := []rune(s)// convert s into a rune
	var lastRune rune // declare a var to store the result
	lastIndex := len(runes) - 1;// get the
	for i:=0; i < len(runes); i++ {
		lastRune = runes[lastIndex]
	}
	return lastRune;

}
