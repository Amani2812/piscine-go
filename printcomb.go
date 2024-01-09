package main

import "fmt"

func printCombinations() {
    for i := 0; i <= 9; i++ {
        for j := i + 1; j <= 9; j++ {
            for k := j + 1; k <= 9; k++ {
                fmt.Print(fmt.Sprintf("%d%d%d%s", i, j, k, ternary(k == 9, "\n", ", ")))
            }
        }
    }
}