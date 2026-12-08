package main

import (
	"fmt"
	"unsafe"
)

const x = unsafe.Sizeof(int(0))

type y [x]int

type s struct {
	a bool
	b int16
	c []int
}

const z = unsafe.Offsetof(s{}.b)

func main() {
	fmt.Println("sizeof(int):", x)
	fmt.Println("offsets of a, b, c:", unsafe.Offsetof(s{}.a), z, unsafe.Offsetof(s{}.c))

	var _ y
}
