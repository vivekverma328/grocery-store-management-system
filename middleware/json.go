package middleware

import (
	"net/http"
	"strings"
)

func JSONMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		// Only check for methods that send body
		if r.Method == http.MethodPost || r.Method == http.MethodPut {

			ct := r.Header.Get("Content-Type")

			if ct == "" || !strings.Contains(ct, "application/json") {
				http.Error(w, "Content-Type must be application/json", http.StatusUnsupportedMediaType)
				return
			}
		}

		next.ServeHTTP(w, r)
	})
}
