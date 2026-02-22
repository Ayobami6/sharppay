package middleware

import (
	"os"
	"time"

	"sharppay/pkg/logger"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func LoggerMiddleware() gin.HandlerFunc {
	env := os.Getenv("APP_ENV")
	if env == "" {
		env = "development"
	}

	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path

		c.Next()

		latency := time.Since(start)
		status := c.Writer.Status()

		logger.Log.Info("Incoming request",
			zap.String("source", path),
			zap.Any("metadata", map[string]interface{}{
				"request_id":  c.GetHeader("X-Request-ID"),
				"status_code": status,
				"duration_ms": float64(latency.Nanoseconds()) / 1e6,
				"environment": env,
			}),
		)
	}
}
