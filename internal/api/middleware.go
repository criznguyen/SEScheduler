package api

import (
	"net/http"
	"strings"
)

const APIKeyHeader = "X-API-Key"
const AuthHeader = "Authorization"

// RequireAPIKey validates API key from X-API-Key or Authorization: Bearer <key>.
// SME: single key from config. Enterprise: lookup from store (TODO).
func RequireAPIKey(apiKey string) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if apiKey == "" {
				next.ServeHTTP(w, r)
				return
			}
			key := r.Header.Get(APIKeyHeader)
			if key == "" {
				if b := r.Header.Get(AuthHeader); strings.HasPrefix(b, "Bearer ") {
					key = strings.TrimPrefix(b, "Bearer ")
				}
			}
			if key != apiKey {
				writeError(w, http.StatusUnauthorized, "unauthorized", "invalid or missing API key")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
