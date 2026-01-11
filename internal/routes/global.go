package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func registerGlobalRoutes(engine *gin.Engine) {
	// 添加健康检查路由
	engine.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"message": "Service is healthy",
		})
	})

	// 注册用户相关路由
	registerUserRoutes(engine)
}
