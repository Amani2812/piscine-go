package piscine

func Swap(a *int, b *int) {
	T := *a
	*b = T
	*a = *b 
}
