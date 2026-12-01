// Copyright © 2016 Alan A. A. Donovan & Brian W. Kernighan.
// License: https://creativecommons.org/licenses/by-nc-sa/4.0/

package format_test

import (
	"fmt"
	"regexp"
	"time"

	"hse-go/lectures/12-reflect/format"
)

func ExampleAny() {
	address := regexp.MustCompile(`0x[0-9a-f]+`)

	fmt.Println(format.Any(int64(1)))
	fmt.Println(format.Any(time.Nanosecond))
	fmt.Println(address.ReplaceAllString(format.Any([]int64{1}), "0x…"))
	fmt.Println(address.ReplaceAllString(format.Any([]time.Duration{time.Nanosecond}), "0x…"))
	// Output:
	// 1
	// 1
	// []int64 0x…
	// []time.Duration 0x…
}
