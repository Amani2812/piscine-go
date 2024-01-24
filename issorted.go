package piscine

func IsSorted(f func(a, b int) int, a []int) bool {
	lenSliceA := len(a)
	if lenSliceA > 1 {
		for i := 0; i < lenSliceA-1; i++ {
			if f(a[i], a[i+1]) > 0 {
				break
			}
			// check if all elements are same
			if i == lenSliceA-2 {
				return true
			}
		}
	}
	// check if the comparison is negative(out of order)
	for i := 0; i < lenSliceA-1; i++ {
		if f(a[i], a[i+1]) < 0 {
			return false
		}
	}
	return true
}
