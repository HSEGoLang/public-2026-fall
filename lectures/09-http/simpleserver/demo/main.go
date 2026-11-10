package main

import (
	"fmt"
	"log"
	"net/http"

	"hse-go/lectures/09-http/simpleserver"
)

func main() {
	router := simpleserver.Router()
	protected := http.HandlerFunc(simpleserver.ProtectedHandler)
	router.Handle("GET /private", simpleserver.AuthMiddleware(protected))

	fmt.Println("Started")
	log.Fatal(http.ListenAndServe("127.0.0.1:8090", simpleserver.LogRequests(router)))
}
