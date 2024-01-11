package piscine

func Swap(a *int, b *int) {
	T := *a
	*a = *b
	*b = T
}
