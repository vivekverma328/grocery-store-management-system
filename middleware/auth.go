package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/vivekverma328/grocery-store-management-system/config"
	"github.com/vivekverma328/grocery-store-management-system/utils"

	"github.com/golang-jwt/jwt/v5"
)

var jwtSecret = []byte(config.GetEnv("JWT_SECRET"))

type contextKey string

const UserIDKey contextKey = "user_id"
const UserRoleKey contextKey = "role"

func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")

		if authHeader == "" {
			utils.HandleError(w, utils.ErrBadRequest("Authorization header is required"))
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")

		if tokenString == authHeader {
			utils.HandleError(w, utils.ErrBadRequest("Bearer token is required"))
			return
		}

		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			return jwtSecret, nil
		})

		if err != nil || !token.Valid {
			utils.HandleError(w, utils.ErrBadRequest("Invalid or expired token"))
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			utils.HandleError(w, utils.ErrBadRequest("Invalid token claims"))
			return
		}

		userIDFloat, ok := claims["user_id"].(float64)
		if !ok {
			utils.HandleError(w, utils.ErrBadRequest("Invalid user ID in token"))
			return
		}

		role, ok := claims["role"].(string)
		if !ok {
			utils.HandleError(w, utils.ErrBadRequest("Invalid role in token"))
			return
		}

		ctx := context.WithValue(r.Context(), UserIDKey, int(userIDFloat))
		ctx = context.WithValue(ctx, UserRoleKey, role)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
