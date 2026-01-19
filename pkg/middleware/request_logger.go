package middleware

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/lithammer/shortuuid/v4"
)

// RequestLogger 请求日志中间件
func RequestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 生成请求ID
		requestID := c.GetHeader("X-Request-ID")
		if requestID == "" {
			requestID = shortuuid.New()
		}
		c.Set("request_id", requestID)

		// 记录请求开始
		start := time.Now()
		path := c.Request.URL.Path
		method := c.Request.Method

		slog.Info("request started",
			"request_id", requestID,
			"method", method,
			"path", path,
			"ip", c.ClientIP(),
		)

		// 处理请求
		c.Next()

		// 记录请求结束
		latency := time.Since(start)
		statusCode := c.Writer.Status()

		slog.Info("request completed",
			"request_id", requestID,
			"method", method,
			"path", path,
			"status", statusCode,
			"latency", latency.String(),
		)
	}
}

// Recovery 恢复中间件
func Recovery() gin.HandlerFunc {
	return gin.Recovery()
}
