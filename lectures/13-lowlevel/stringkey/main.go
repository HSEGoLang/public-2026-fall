package main

import (
	"fmt"
	"strings"
	"unsafe"
)

// changeFirstByte намеренно нарушает требование неизменяемости строки.
func changeFirstByte(s string) {
	b := unsafe.Slice(unsafe.StringData(s), len(s))
	b[0] = 'b'
}

func main() {
	key := strings.Clone("cat")
	counts := map[string]int{key: 1, "bat": 2}

	changeFirstByte(key)

	for k := range counts {
		fmt.Println(k)
	}
}
