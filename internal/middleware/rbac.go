package middleware

// import (
// 	"net/http"
// 	"user-management/internal/repositories"
// 	"user-management/internal/utils"
// )

// // RBACMiddleware provides role-based access control middleware
// type RBACMiddleware struct {
// 	roleRepo *repositories.RoleRepository
// }

// // NewRBACMiddleware creates a new RBAC middleware
// func NewRBACMiddleware(roleRepo *repositories.RoleRepository) *RBACMiddleware {
// 	return &RBACMiddleware{
// 		roleRepo: roleRepo,
// 	}
// }

// // RequireRole checks if the user has the required role
// func (m *RBACMiddleware) RequireRole(roleName string) func(http.Handler) http.Handler {
// 	return func(next http.Handler) http.Handler {
// 		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
// 			// Get user roles from context
// 			userRoles, ok := r.Context().Value("user_roles").([]string)
// 			if !ok {
// 				utils.RespondWithError(w, http.StatusUnauthorized, "User roles not found in request context")
// 				return
// 			}

// 			// Check if the user has the required role
// 			hasRole := false
// 			for _, role := range userRoles {
// 				if role == roleName {
// 					hasRole = true
// 					break
// 				}
// 			}

// 			if !hasRole {
// 				utils.RespondWithError(w, http.StatusForbidden, "Insufficient permissions")
// 				return
// 			}

// 			// Call the next handler
// 			next.ServeHTTP(w, r)
// 		})
// 	}
// }
