package simpleserver

import (
	"fmt"
	"net/http"
)

func Pong(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if name == "" {
		name = "gopher"
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = fmt.Fprintf(w, "pong, %s", name)
}

func RunTLSServer() error {
	return http.ListenAndServeTLS("127.0.0.1:8443", "cert.crt", "private.key",
		http.HandlerFunc(Pong))
}
