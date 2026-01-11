package routes

import (
	"log"
	"time"

	"github.com/gin-gonic/gin"
)

// LoggerMiddleware 日志中间件示例
func LoggerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		// 处理请求
		c.Next()

		// 记录请求信息
		latency := time.Since(start)
		log.Printf("[%s] %s %s - %v",
			c.Request.Method,
			c.Request.RequestURI,
			c.ClientIP(),
			latency,
		)
	}
}

// AuthMiddleware 认证中间件示例
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 示例：检查 Authorization header
		token := c.GetHeader("Authorization")
		if token == "" {
			c.JSON(401, gin.H{
				"error":   "unauthorized",
				"message": "Missing authorization token",
			})
			c.Abort()
			return
		}

		// TODO: 实际的 token 验证逻辑
		// 这里只是示例

		c.Next()
	}
}

// RateLimitMiddleware 限流中间件示例
func RateLimitMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// TODO: 实现限流逻辑
		// 例如使用 redis 或内存计数器

		c.Next()
	}
}
