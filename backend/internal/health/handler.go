package health

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

const databaseCheckTimeout = 2 * time.Second

type DatabasePinger interface {
	Ping(context.Context) error
}

func Register(router *gin.Engine, database DatabasePinger) {
	router.GET("/health", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), databaseCheckTimeout)
		defer cancel()

		if err := database.Ping(ctx); err != nil {
			slog.Error("database health check failed", "error", err)
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"status":   "unavailable",
				"database": "unavailable",
			})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"status":   "ok",
			"database": "ok",
		})
	})
}
