// Package server assembles the Gin engine: global middleware plus every
// module's routes, registered in router.go.
package server

import (
	"log/slog"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"estudiolubrano/api/internal/config"
	"estudiolubrano/api/internal/middleware"
)

type Deps struct {
	Config *config.Config
	Logger *slog.Logger
	DB     *pgxpool.Pool
	Redis  *redis.Client
}

func New(deps Deps) *gin.Engine {
	if deps.Config.Env != "development" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(middleware.Recovery(deps.Logger))
	r.Use(middleware.RequestLogger(deps.Logger))
	r.Use(middleware.CORS(frontendOrigin(deps.Config.Env)))

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	RegisterRoutes(r, deps)

	return r
}

func frontendOrigin(env string) string {
	if env == "development" {
		return "http://localhost:3000"
	}
	return "https://app.estudiolubrano.com" // TODO: replace with real prod domain
}
