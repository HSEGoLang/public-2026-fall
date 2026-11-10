package httpserver

import (
	"net/http"
)

func NewHandler() http.Handler {
	return http.HandlerFunc(pong)
}
