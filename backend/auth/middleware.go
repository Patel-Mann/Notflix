package auth

import (
	"net/http"
	"strings"

	"github.com/patel-mann/notflix/backend/common"
)

func JWTMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			common.RespondWithError(w, http.StatusUnauthorized, "Authorization header required")
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			common.RespondWithError(w, http.StatusUnauthorized, "Invalid authorization format")
			return
		}

		claims, err := ValidateToken(parts[1])
		if err != nil {
			common.RespondWithError(w, http.StatusUnauthorized, "Invalid or expired token")
			return
		}

		r.Header.Set("X-User-ID", string(rune(claims.UserID)))
		next.ServeHTTP(w, r)
	})
}
