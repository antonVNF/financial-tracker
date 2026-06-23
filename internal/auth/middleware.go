package auth

import (
	"context"
	"net/http"
	"strings"
)

type contextKey string

const UserIdKey contextKey = "userID"

func AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "missing authorization header", http.StatusUnauthorized)
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			http.Error(w, "invalid authorization header format (expected 'Bearer <token>')", http.StatusUnauthorized)
			return
		}
		token := parts[1]

		userId, err := ParseToken(token)
		if err != nil {
			http.Error(w, "Parse token error", http.StatusBadRequest)
			return
		}

		ctx := context.WithValue(r.Context(), UserIdKey, userId)

		next.ServeHTTP(w, r.WithContext(ctx))
	}
}
