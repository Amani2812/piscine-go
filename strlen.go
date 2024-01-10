package piscine

import ("unicode/utf8")
func StrLen(s string) int {
	count := utf8.RuneCountInString(string)
	return count 
}