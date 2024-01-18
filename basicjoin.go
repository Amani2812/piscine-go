package piscine

func BasicJoin(elems []string) string {
	str := []string{"Hello", "World"}
    result := strings.Join(str, " ")
    fmt.Println(result)