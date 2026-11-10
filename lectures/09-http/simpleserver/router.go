package simpleserver

import (
	"encoding/json"
	"io"
	"net/http"
)

func Router() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /pong/{name}", Pong)
	mux.HandleFunc("GET /go", redirectToPong)
	mux.HandleFunc("POST /echo", echo)

	return mux
}

func redirectToPong(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/pong/gopher", http.StatusFound)
}

type echoMessage struct {
	Message string `json:"message"`
}

func echo(w http.ResponseWriter, r *http.Request) {
	var input *echoMessage

	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 4096))

	if err != nil || json.Unmarshal(data, &input) != nil || input == nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(input)
}
