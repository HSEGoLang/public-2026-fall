package main

import (
	"fmt"
	"os"
	"runtime"
)

func openFile() {
	f, err := os.Open(os.DevNull)
	if err != nil {
		panic(err)
	}

	fmt.Println("Opened file:", f.Name())
}

func main() {
	for range 3 {
		openFile()
	}

	runtime.GC()
	fmt.Println("Done")
}
