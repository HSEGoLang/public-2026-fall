package httpserver

import (
	"net/http"
	"time"
)

func pong(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	timer := time.NewTimer(20 * time.Millisecond)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return
	case <-timer.C:
		_, _ = w.Write([]byte("pong"))
	}
}
