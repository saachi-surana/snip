package middleware

import (
	"context"
	"database/sql"
	"net/http"
	"os"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

type contextKey string

const UserIDKey contextKey = "userID"

func Auth(db *sql.DB) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var userID int
			var found bool

			// Try Bearer JWT first
			if authHeader := r.Header.Get("Authorization"); strings.HasPrefix(authHeader, "Bearer ") {
				tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
				secret := os.Getenv("JWT_SECRET")
				token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
					return []byte(secret), nil
				}, jwt.WithValidMethods([]string{"HS256"}))
				if err == nil && token.Valid {
					if claims, ok := token.Claims.(jwt.MapClaims); ok {
						if id, ok := claims["user_id"].(float64); ok {
							userID = int(id)
							found = true
						}
					}
				}
			}

			// Try X-API-Key header
			if !found {
				if apiKey := r.Header.Get("X-API-Key"); apiKey != "" {
					var id int
					err := db.QueryRowContext(r.Context(),
						"SELECT id FROM users WHERE api_key = $1", apiKey).Scan(&id)
					if err == nil {
						userID = id
						found = true
					}
				}
			}

			if !found {
				http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
				return
			}

			ctx := context.WithValue(r.Context(), UserIDKey, userID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
