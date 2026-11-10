package simpleserver

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPongRoute(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/pong/otter", nil)
	w := httptest.NewRecorder()

	Router().ServeHTTP(w, r)

	if w.Code != http.StatusOK || w.Body.String() != "pong, otter" {
		t.Fatalf("got %d %q, want 200 pong, otter", w.Code, w.Body.String())
	}
}
