package main

import (
	"log"
	"net/http"
	_ "net/http/pprof"
	"time"
)

// START OMIT
var sample = make([]byte, 1<<20)

func Alloc() {
	for {
		sample = make([]byte, len(sample))

		time.Sleep(time.Second)
	}
}

func main() {
	for i := 0; i < 10000; i++ {
		go func() {
			select {}
		}()
	}

	go Alloc()

	log.Fatal(http.ListenAndServe("127.0.0.1:6060", nil))
}

// END OMIT
