package simpleserver

import (
	"context"
	"fmt"
	"net/http"
)

type User struct{ Name string }

type userKey struct{}

func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer demo-token" {
			w.Header().Set("WWW-Authenticate", "Bearer")
			http.Error(w, "unauthorized", http.StatusUnauthorized)

			return
		}

		user := User{Name: "gopher"}
		ctx := context.WithValue(r.Context(), userKey{}, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func ProtectedHandler(w http.ResponseWriter, r *http.Request) {
	user, ok := r.Context().Value(userKey{}).(User)
	if !ok {
		http.Error(w, "user missing", http.StatusUnauthorized)
		return
	}

	_, _ = fmt.Fprintf(w, "pong, %s", user.Name)
}
