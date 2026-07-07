// Package middleware holds the cross-cutting Gin middleware (auth, rbac,
// logging, recovery, cors) that route groups compose in server/router.go.
package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"

	"estudiolubrano/api/internal/platform/httpx"
)

const (
	ContextUserIDKey = "userID"
	ContextRoleKey   = "role"
)

type Claims struct {
	UserID string `json:"sub"`
	Role   string `json:"role"`
	Typ    string `json:"typ"`
	jwt.RegisteredClaims
}

// Auth parses the Bearer access token, validates it, and stores the user id
// and role in the request context for downstream handlers and RequireRole.
// It rejects refresh tokens presented as access tokens (typ != "access") so
// a leaked refresh token can't be used directly against protected routes.
func Auth(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" || !strings.HasPrefix(header, "Bearer ") {
			httpx.HandleError(c, ginLogger(c), httpx.Unauthorized("Token no provisto"))
			c.Abort()
			return
		}
		tokenStr := strings.TrimPrefix(header, "Bearer ")

		claims := &Claims{}
		token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (any, error) {
			return []byte(jwtSecret), nil
		})
		if err != nil || !token.Valid || claims.Typ != "access" {
			httpx.HandleError(c, ginLogger(c), httpx.Unauthorized("Token inválido o expirado"))
			c.Abort()
			return
		}

		c.Set(ContextUserIDKey, claims.UserID)
		c.Set(ContextRoleKey, claims.Role)
		c.Next()
	}
}
