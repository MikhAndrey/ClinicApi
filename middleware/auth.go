package middleware

import (
	"context"
	"net/http"
	"strings"

	"clinicapi/auth"
)

type contextKey string

const (
	ContextKeyUserID      = contextKey("user_id")
	ContextKeyPermissions = contextKey("permissions")
)

// Extract and verify JWT, then pass claims into context
func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if !strings.HasPrefix(authHeader, "Bearer ") {
			http.Error(w, "Missing or invalid token", http.StatusUnauthorized)
			return
		}
		token := strings.TrimPrefix(authHeader, "Bearer ")

		claims, err := auth.VerifyAccessToken(token)
		if err != nil {
			http.Error(w, "Invalid or expired token", http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), ContextKeyUserID, claims.UserID)
		ctx = context.WithValue(ctx, ContextKeyPermissions, claims.Permissions)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
