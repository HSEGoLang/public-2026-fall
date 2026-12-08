package main

import (
	"fmt"
	"os"
	"syscall"
)

func main() {
	fmt.Printf("Process ID: %d\n", syscall.Getpid())
	fmt.Printf("User ID: %d, Group ID: %d\n", syscall.Getuid(), syscall.Getgid())

	// Работа с файлами через syscall
	fd, err := syscall.Open("testfile.txt", syscall.O_RDWR|syscall.O_CREAT, 0o644)
	if err != nil {
		fmt.Printf("Error opening file: %v\n", err)
		return
	}
	defer syscall.Close(fd)
	defer os.Remove("testfile.txt")

	// Запись в файл
	data := []byte("Hello from syscall!\n")

	n, err := syscall.Write(fd, data)
	if err != nil {
		fmt.Printf("Error writing: %v\n", err)
		return
	}

	fmt.Printf("Written %d bytes\n", n)
}
