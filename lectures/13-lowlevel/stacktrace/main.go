package main

import (
	"fmt"
	"runtime"
)

func inlined() {
	showStack()
}

func showStack() {
	var pcs [10]uintptr

	n := runtime.Callers(0, pcs[:])

	frames := runtime.CallersFrames(pcs[:n])
	for {
		frame, more := frames.Next()
		fmt.Printf("%s\n\t%s:%d\n", frame.Function, frame.File, frame.Line)

		if !more {
			break
		}
	}
}

func main() {
	inlined()
}
