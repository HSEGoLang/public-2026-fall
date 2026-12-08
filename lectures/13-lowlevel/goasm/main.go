//go:build amd64

package main

import "fmt"

// add складывает два числа.
// Реализация на ассемблере в add_amd64.s
func add(a, b int64) int64

func main() {
	x, y := int64(10), int64(32)
	result := add(x, y)
	fmt.Printf("%d + %d = %d\n", x, y, result)
}
