package httptest

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPing(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/pong/gopher" {
			http.NotFound(w, r)
			return
		}

		_, _ = w.Write([]byte("pong, gopher"))
	}))
	defer srv.Close()

	body, err := NewAPIClient(srv.URL).Ping(t.Context())
	if err != nil || body != "pong, gopher" {
		t.Fatalf("got %q, %v", body, err)
	}
}
