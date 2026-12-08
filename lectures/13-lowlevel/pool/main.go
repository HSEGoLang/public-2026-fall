package main

import (
	"encoding/hex"
	"fmt"
	"sync"
)

// START OMIT
var pool = sync.Pool{New: func() any { return &Decoder{} }}

type Decoder struct {
	buf [1 << 20]byte
}

func New() *Decoder {
	return pool.Get().(*Decoder)
}

func (c *Decoder) Close() {
	pool.Put(c)
}

// END OMIT

func main() {
	d := New()
	defer d.Close()

	n, err := hex.Decode(d.buf[:], []byte("476f"))
	if err != nil {
		panic(err)
	}

	fmt.Println(string(d.buf[:n]))
}
