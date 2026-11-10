package httpserver

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPong(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/pong", nil)
	w := httptest.NewRecorder()

	NewHandler().ServeHTTP(w, r)

	if w.Code != http.StatusOK || w.Body.String() != "pong" {
		t.Fatalf("got %d %q, want 200 pong", w.Code, w.Body.String())
	}
}
