package httpx

import "github.com/gin-gonic/gin"

// BindJSON binds and validates the request body against dst (a struct with
// `binding` tags). On failure it returns a ready-to-use *AppError so callers
// can just `if err := httpx.BindJSON(c, &req); err != nil { return err }`.
func BindJSON(c *gin.Context, dst any) *AppError {
	if err := c.ShouldBindJSON(dst); err != nil {
		return BadRequest("Datos inválidos", err)
	}
	return nil
}
