package middleware

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"BlogManagement/internal/services"
)

// AuthMiddleware проверяет JWT токен и устанавливает контекст пользователя
func AuthMiddleware(userService *services.UserService, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			sendAuthError(w, "Authorization header missing")
			return
		}
		const bearerPrefix = "Bearer "

		if !strings.HasPrefix(authHeader, bearerPrefix) {
			sendAuthError(w, "Invalid authorization header format")
			return
		}
		tokenString := strings.TrimSpace(authHeader[len(bearerPrefix):])

		claims, err := userService.ValidateToken(tokenString)
		if err != nil {
			sendAuthError(w, fmt.Sprintf("Invalid token: %v", err))
			return
		}
		ctx := context.WithValue(r.Context(), "user_id", claims.UserId)
		next.ServeHTTP(w, r.WithContext(ctx))
	}
}

// GetUserIDFromContext извлекает ID пользователя из контекста
func GetUserIDFromContext(r *http.Request) (uint, bool) {
	id, ok := r.Context().Value("user_id").(uint)
	return id, ok
}

func sendAuthError(w http.ResponseWriter, message string) {

	w.Header().Set("WWW-Authenticate", `Bearer realm="api"`)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	json.NewEncoder(w).Encode(map[string]string{
		"error":   "unauthorized",
		"message": message,
	})
}
