package main

import (
	"log"

	"hse-go/lectures/09-http/keepalive"
)

func main() {
	if err := keepalive.Run(false, false); err != nil {
		log.Fatal(err)
	}
}
