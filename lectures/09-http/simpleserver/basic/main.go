package main

import (
	"fmt"
	"log"
	"net/http"
)

type pongHandler struct{}

func (pongHandler) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = fmt.Fprintln(w, "pong")
}

func main() {
	log.Fatal(http.ListenAndServe("127.0.0.1:8090", pongHandler{}))
}
