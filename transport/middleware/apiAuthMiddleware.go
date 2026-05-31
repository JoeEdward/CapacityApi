package middleware

import (
	"CapacityApp/ent/apitoken"
	"CapacityApp/transport"
	"context"
	"net/http"
	"time"

	"github.com/gorilla/mux"
)

func ApiAuthMiddleware(server *transport.Server) mux.MiddlewareFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := r.Header.Get("Authorization")

			t, err := server.DB.APIToken.Query().Where(apitoken.Token(token)).Only(context.Background())
			if err != nil {
				http.Error(w, "Invalid API token", http.StatusUnauthorized)
				return
			}

			if t.ExpiresAt.Before(time.Now()) {
				http.Error(w, "API token expired", http.StatusUnauthorized)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
