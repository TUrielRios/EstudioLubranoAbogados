package middleware

import (
	"slices"

	"github.com/gin-gonic/gin"

	"estudiolubrano/api/internal/platform/httpx"
)

// RequireRole restricts a route group to the given roles. Applied
// declaratively at route-group registration in server/router.go, never
// scattered inside individual handlers.
func RequireRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get(ContextRoleKey)
		roleStr, _ := role.(string)
		if !exists || !slices.Contains(roles, roleStr) {
			httpx.HandleError(c, ginLogger(c), httpx.Forbidden("No tenés permisos para esta acción"))
			c.Abort()
			return
		}
		c.Next()
	}
}
