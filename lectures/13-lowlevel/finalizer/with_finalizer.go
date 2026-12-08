package main

import (
	"fmt"
	"os"
	"runtime"
)

type File struct {
	*os.File
}

func NewFile(name string) (*File, error) {
	f, err := os.Open(name)
	if err != nil {
		return nil, err
	}

	ff := &File{File: f}
	runtime.SetFinalizer(ff, func(f *File) {
		fmt.Println("Finalizer: closing", f.Name())

		if err := f.File.Close(); err != nil {
			fmt.Println(err)
		}
	})

	return ff, nil
}

func (f *File) Close() error {
	runtime.SetFinalizer(f, nil)
	return f.File.Close()
}

func main() {
	if _, err := NewFile(os.DevNull); err != nil {
		panic(err)
	}

	f, err := NewFile(os.DevNull)
	if err != nil {
		panic(err)
	}

	if err := f.Close(); err != nil {
		panic(err)
	}

	fmt.Println("Explicit close:", f.Name())

	runtime.GC()
}
