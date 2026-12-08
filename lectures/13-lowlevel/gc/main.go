package main

import (
	"fmt"
	"runtime"
)

type entry struct{ name string }

func register() {
	item := &entry{name: "cache"}
	runtime.SetFinalizer(item, func(e *entry) {
		fmt.Println("Finalized:", e.name)
	})
}

func main() {
	register()
	runtime.GC()
	fmt.Println("Done")
}
