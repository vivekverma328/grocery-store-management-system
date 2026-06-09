package middleware

import (
	"net/http"

	"github.com/vivekverma328/grocery-store-management-system/utils"
)

func RoleMiddleware(allowedRoles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			roleValue := r.Context().Value(UserRoleKey)

			role, ok := roleValue.(string)
			if !ok {
				utils.HandleError(w, utils.ErrBadRequest("User role not found"))
				return
			}

			for _, allowedRole := range allowedRoles {
				if role == allowedRole {
					next.ServeHTTP(w, r)
					return
				}
			}

			utils.HandleError(w, utils.ErrBadRequest("You are not allowed to perform this action"))
		})
	}
}
